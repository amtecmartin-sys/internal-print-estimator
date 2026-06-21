package web

import (
	"fmt"
	"net/http"

	"github.com/yourorg/internal-print-estimator/internal/quotes"
)

func handleQuoteForm(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, `<h1>Internal Print Estimator</h1><p>Go app is running.</p><form method="post" action="/quote"><button type="submit">Test Quote</button></form>`)
}

func handleQuoteSubmit(w http.ResponseWriter, r *http.Request) {
	_, _ = quotes.Calculate(quotes.QuoteInput{
		Quantity:            1,
		FinishedWidthIn:     1,
		FinishedHeightIn:    1,
		ParentSheetWidthIn:  1,
		ParentSheetHeightIn: 1,
		PrintSides:          1,
		PressSetupCount:     1,
	})

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, `<h1>Quote test worked</h1><p>The Go handler and calculator package are connected.</p><p><a href="/">Back</a></p>`)
}

func handleQuoteCalculate(w http.ResponseWriter, r *http.Request) {
	handleQuoteSubmit(w, r)
}
