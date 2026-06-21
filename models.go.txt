package quotes

type QuoteInput struct {
 CustomerName        string
 JobName             string
 Description         string
 Quantity            int
 FinishedWidthIn     float64
 FinishedHeightIn    float64
 PrintSides          int
 StockID             int
 StockName           string
 ColorCount          int
 ColorSpec           string
 InkCoveragePct      float64
 ParentSheetWidthIn  float64
 ParentSheetHeightIn float64
 PressSetupCount     int
 TargetMarginPct     float64

 OverheadMultiplier  float64
 PrepressHours       float64
 PrepressRate        float64
 PressCleanupHours   float64
 PressHourlyRate     float64
 PressSetupHours     float64
 PlateCostEach       float64
 InkSqftRate         float64
 TrimHourlyRate      float64
 PackagingUnitCost   float64
 PackagingLaborRate  float64
 PackagingLaborHours float64
 CartonCount         float64
 StockSpoilagePct    float64
 StockCostPerSheet   float64
}

type QuoteBreakdown struct {
 PaperCost          float64
 PlateCost          float64
 PrepressCost       float64
 PressCleanupCost   float64
 PressSetupCost     float64
 PressRunCost       float64
 InkCost            float64
 TrimCost           float64
 PackagingCost      float64
 PackagingLaborCost float64
 OverheadCost       float64
}

type QuoteResult struct {
 PiecesUp               int
 AdjustedParentSheetQty float64
 RunHours               float64
 InkSquareFeet          float64
 TotalCost              float64
 CostPerUnit            float64
 SellPrice              float64
 SellPricePerUnit       float64
 Breakdown              QuoteBreakdown
}
