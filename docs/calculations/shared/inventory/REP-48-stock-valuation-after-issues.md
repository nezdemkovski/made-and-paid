# REP-48 · Stock valuation after issues

[Register](../../README.md) · [Shared / inventory](../../reports.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated inputs

**Code reviewed** 24 December 2026 · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Value remaining units without changing the prior average acquisition price.

## Legal basis

**Review on 24 December 2026** · Czech rules in force in December 2026.

[Accounting Act § 25(4)](https://www.zakonyprolidi.cz/cs/1991-563#p25) and [Decree 500/2002 § 49(3)](https://www.zakonyprolidi.cz/cs/2002-500#p49) permit the weighted-average issue method. The algorithm preserves the existing average on an issue. At inventory count, [Accounting Act § 26(1)](https://www.zakonyprolidi.cz/cs/1991-563#p26) requires a lower selling price less selling costs when it falls below carrying cost.

## Current implementation

[Issues](../../../../support/tax/inventory/valuation.go#L48) · [Stocktake value](../../../../support/tax/inventory/valuation.go#L18) · [Item form](../../../../resources/js/features/inventory/components/item-form.tsx#L295) · [Item detail](../../../../actions/inventory.go#L247) · [MCP detail](../../../../actions/mcp_sales_inventory.go#L57) · [2026_12_24_000005_stock_valuation.go](../../../../database/migrations/2026_12_24_000005_stock_valuation.go)

## Formula and rounding

Issues preserve average acquisition cost. Multiply current stock by the unrounded average and round to currency precision. With an explicit nonnegative net selling price per unit, cap total net proceeds at purchase value, rounding the final amount to currency precision. Retail estimates and margins stay separate.

## Expected calculation and worked example

Two units at CZK 100 and one at 130 followed by one issue leave two units costing 220. A sale price of 90 less selling costs of 5 gives declared net proceeds of 85 per unit. The stocktake value is 170. The retail estimate remains 180.

## Edge cases

Leave net proceeds blank if unknown. No stocktake value is returned without a known acquisition basis or positive quantity. This is a live estimate. Refresh the declared price at each count and preserve the dated evidence separately. The app does not post an impairment entry or recreate a historical valuation.

## Tests

[Cap, fractional units and missing basis](../../../../support/tax/inventory/valuation_test.go#L97) · [Issue and price edits](../../../../tests/feature/inventory_test.go#L692) · [Browser creation](../../../../tests/e2e/tests/inventory.spec.ts#L27)
