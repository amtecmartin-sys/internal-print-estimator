package quotes

import "errors"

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

	return QuoteResult{}, nil
}
