package quotes

import (
	"errors"
	"math"
)

func Calculate(input QuoteInput) (QuoteResult, error) {
	if input.Quantity <= 0 {
		return QuoteResult{}, errors.New("quantity must be greater than zero")
	}
	if input.FinishedWidthIn <= 0 || input.FinishedHeightIn <= 0 {
		return QuoteResult{}, errors.New("finished dimensions must be greater than zero")
	}
	if input.ParentSheetWidthIn <= 0 || input.ParentSheetHeightIn <= 0 {
		return QuoteResult{}, errors.New("parent sheet dimensions must be greater than zero")
	}
	if input.PrintSides <= 0 {
		input.PrintSides = 1
	}
	if input.PressSetupCount <= 0 {
		input.PressSetupCount = 1
	}
	if input.TargetMarginPct <= 0 {
		input.TargetMarginPct = 0.35
	}
	if input.TargetMarginPct >= 1 {
		return QuoteResult{}, errors.New("target margin must be less than 1")
	}

	piecesUpA := int(math.Floor(input.ParentSheetWidthIn/input.FinishedWidthIn) *
		math.Floor(input.ParentSheetHeightIn/input.FinishedHeightIn))
	piecesUpB := int(math.Floor(input.ParentSheetWidthIn/input.FinishedHeightIn) *
		math.Floor(input.ParentSheetHeightIn/input.FinishedWidthIn))

	piecesUp := maxInt(piecesUpA, piecesUpB)
	if piecesUp <= 0 {
		return QuoteResult{}, errors.New("job does not fit on parent sheet")
	}

	baseSheets := math.Ceil(float64(input.Quantity) / float64(piecesUp))
	adjustedSheets := math.Ceil(baseSheets * (1 + input.StockSpoilagePct))

	plateCount := float64(input.ColorCount * input.PrintSides)
	paperCost := adjustedSheets * input.StockCostPerSheet
	plateCost := plateCount * input.PlateCostEach
	prepressCost := input.PrepressHours * input.PrepressRate
	pressCleanupCost := input.PressCleanupHours * input.PressHourlyRate
	pressSetupCost := input.PressSetupHours * input.PressHourlyRate * float64(input.PressSetupCount)

	runHours := adjustedSheets / 10000.0
	pressRunCost := runHours * input.PressHourlyRate

	inkSquareFeet := adjustedSheets * input.ParentSheetWidthIn * input.ParentSheetHeightIn / 144.0
	inkCost := inkSquareFeet * input.InkSqftRate

	trimCost := estimateTrimHours(input.Quantity) * input.TrimHourlyRate
	packagingCost := input.CartonCount * input.PackagingUnitCost
	packagingLaborCost := input.PackagingLaborHours * input.PackagingLaborRate

	subtotalBeforeOverhead := paperCost +
		plateCost +
		prepressCost +
		pressCleanupCost +
		pressSetupCost +
		pressRunCost +
		inkCost +
		trimCost +
		packagingCost +
		packagingLaborCost

	overheadCost := subtotalBeforeOverhead * input.OverheadMultiplier
	totalCost := subtotalBeforeOverhead + overheadCost
	costPerUnit := totalCost / float64(input.Quantity)

	sellPrice := totalCost / (1 - input.TargetMarginPct)
	sellPricePerUnit := sellPrice / float64(input.Quantity)

	return QuoteResult{
		PiecesUp:               piecesUp,
		AdjustedParentSheetQty: adjustedSheets,
		RunHours:               round4(runHours),
		InkSquareFeet:          round2(inkSquareFeet),
		TotalCost:              round2(totalCost),
		CostPerUnit:            round4(costPerUnit),
		SellPrice:              round2(sellPrice),
		SellPricePerUnit:       round4(sellPricePerUnit),
		Breakdown: QuoteBreakdown{
			PaperCost:          round2(paperCost),
			PlateCost:          round2(plateCost),
			PrepressCost:       round2(prepressCost),
			PressCleanupCost:   round2(pressCleanupCost),
			PressSetupCost:     round2(pressSetupCost),
			PressRunCost:       round2(pressRunCost),
			InkCost:            round2(inkCost),
			TrimCost:           round2(trimCost),
			PackagingCost:      round2(packagingCost),
			PackagingLaborCost: round2(packagingLaborCost),
			OverheadCost:       round2(overheadCost),
		},
	}, nil
}

func estimateTrimHours(quantity int) float64 {
	return float64(quantity) / 5200.0
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func round4(v float64) float64 {
	return math.Round(v*10000) / 10000
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
