# Excel Formula Map

This document maps workbook concepts into Go logic.

## Workbook tabs

- `UV-SheetQs`
- `STOCKS`
- `PRESS PROFILES`
- `FINISHING PROFILES`
- `BUSINESS SETTINGS`
- `HISTORICAL JOBS`
- `HISTORICAL JOBS COST`

## Core logic

### Pieces-up
Use both orientations and take the max.

### Base sheets
ceil(quantity / pieces_up)

### Adjusted sheets
ceil(base_sheets * (1 + spoilage_pct))

### Plate count
color_count * print_sides

### Run hours
initial parity assumption:
adjusted_sheets / 10000

### Ink area
adjusted_sheets * parent_width * parent_height / 144

### Overhead
subtotal_before_overhead * overhead_multiplier

### Sell price
total_cost / (1 - target_margin_pct)
