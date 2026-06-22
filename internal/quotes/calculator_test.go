package quotes

import "testing"

func TestCalculateDefaultQuote(t *testing.T) {
	result, err := Calculate(QuoteInput{
		Quantity:            5000,
		FinishedWidthIn:     5.5,
		FinishedHeightIn:    8.5,
		PrintSides:          2,
		ColorCount:          4,
		ParentSheetWidthIn:  28,
		ParentSheetHeightIn: 40,
		PressSetupCount:     1,
		TargetMarginPct:     0.35,
		StockCostPerSheet:   0.40,
		StockSpoilagePct:    0.05,
		PrepressHours:       1,
		PrepressRate:        35,
		PressCleanupHours:   1,
		PressHourlyRate:     63,
		PressSetupHours:     2,
		PlateCostEach:       15,
		InkSqftRate:         0.006,
		TrimHourlyRate:      36.5,
		PackagingUnitCost:   1.5,
		PackagingLaborRate:  25,
		PackagingLaborHours: 0.45,
		CartonCount:         3,
		OverheadMultiplier:  0.75,
	})
	if err != nil {
		t.Fatalf("Calculate returned error: %v", err)
	}

	if result.PiecesUp != 21 {
		t.Fatalf("PiecesUp = %d, want 21", result.PiecesUp)
	}
	if result.AdjustedParentSheetQty != 251 {
		t.Fatalf("AdjustedParentSheetQty = %v, want 251", result.AdjustedParentSheetQty)
	}
	if result.TotalCost != 889.95 {
		t.Fatalf("TotalCost = %v, want 889.95", result.TotalCost)
	}
	if result.SellPrice != 1369.15 {
		t.Fatalf("SellPrice = %v, want 1369.15", result.SellPrice)
	}
}
