package web

import (
	"html/template"
	"net/http"
	"strconv"

	"github.com/yourorg/internal-print-estimator/internal/quotes"
)

func handleQuoteForm(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("layout.html", "quote_form.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := tmpl.ExecuteTemplate(w, "layout", nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func handleQuoteCalculate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	input := quotes.QuoteInput{
		CustomerName:        r.FormValue("customer_name"),
		JobName:             r.FormValue("job_name"),
		Description:         r.FormValue("description"),
		Quantity:            atoi(r.FormValue("quantity")),
		FinishedWidthIn:     atof(r.FormValue("finished_width_in")),
		FinishedHeightIn:    atof(r.FormValue("finished_height_in")),
		PrintSides:          atoi(r.FormValue("print_sides")),
		ColorCount:          atoi(r.FormValue("color_count")),
		ColorSpec:           r.FormValue("color_spec"),
		InkCoveragePct:      atof(r.FormValue("ink_coverage_pct")),
		ParentSheetWidthIn:  atof(r.FormValue("parent_sheet_width_in")),
		ParentSheetHeightIn: atof(r.FormValue("parent_sheet_height_in")),
		PressSetupCount:     atoi(r.FormValue("press_setup_count")),
		TargetMarginPct:     atof(r.FormValue("target_margin_pct")),

		StockName:           r.FormValue("stock_name"),
		StockCostPerSheet:   atof(r.FormValue("stock_cost_per_sheet")),
		StockSpoilagePct:    atof(r.FormValue("stock_spoilage_pct")),
		PrepressHours:       atof(r.FormValue("prepress_hours")),
		PrepressRate:        atof(r.FormValue("prepress_rate")),
		PressCleanupHours:   atof(r.FormValue("press_cleanup_hours")),
		PressHourlyRate:     atof(r.FormValue("press_hourly_rate")),
		PressSetupHours:     atof(r.FormValue("press_setup_hours")),
		PlateCostEach:       atof(r.FormValue("plate_cost_each")),
		InkSqftRate:         atof(r.FormValue("ink_sqft_rate")),
		TrimHourlyRate:      atof(r.FormValue("trim_hourly_rate")),
		PackagingUnitCost:   atof(r.FormValue("packaging_unit_cost")),
		PackagingLaborRate:  atof(r.FormValue("packaging_labor_rate")),
		PackagingLaborHours: atof(r.FormValue("packaging_labor_hours")),
		CartonCount:         atof(r.FormValue("carton_count")),
		OverheadMultiplier:  atof(r.FormValue("overhead_multiplier")),
	}

	result, err := quotes.Calculate(input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	tmpl, err := template.ParseFiles("quote_result.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, "content", result); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func atoi(v string) int {
	i, _ := strconv.Atoi(v)
	return i
}

func atof(v string) float64 {
	f, _ := strconv.ParseFloat(v, 64)
	return f
}
