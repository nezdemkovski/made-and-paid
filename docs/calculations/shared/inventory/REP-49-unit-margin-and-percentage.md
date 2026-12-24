# REP-49 · Unit margin and percentage

[Register](../../README.md) · [Shared / inventory](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Show gross profit per unit relative to its selling price.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Value](../../../../support/tax/inventory/inventory.go#L80), [margin](../../../../support/tax/inventory/inventory.go#L113)

## Formula and rounding

If the average exists, unit margin = retail − average, rounded to the currency precision for display. The percentage uses the unrounded difference. For positive retail price, percentage = 100 × difference / retail to one decimal. Issues use the movement price and average at that point.

## Expected calculation and worked example

A retail price of 20 and average cost of 13 give 7 unit margin and 35.0% margin.

## Edge cases

Check zero retail price and a sale below cost.

## Tests

Direct coverage in [free issues and paid sale margins](../../../../support/tax/inventory/valuation_test.go#L54).

Related suite examples: [average cost](../../../../tests/feature/inventory_test.go#L159), [negative stock](../../../../tests/feature/inventory_test.go#L211), [foreign prices](../../../../tests/feature/inventory_test.go#L567), [margin](../../../../tests/feature/inventory_test.go#L630).
