# REP-50 · Monthly movement margin

[Register](../../README.md) · [Shared / inventory](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Weight realized margins by sales revenue while keeping signed quantities.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Value](../../../../support/tax/inventory/inventory.go#L92), [InventoryMovesOverviewOf](../../../../actions/inventory_moves.go#L441)

## Formula and rounding

Period receipts are positive and issues negative. Average margin = 100 × sum of absolute quantity × unit profit / revenue to one decimal. Include only issues with a known average and positive price in profit and revenue. The signed issue quantity includes every issue in the selected period. An empty set of movement IDs selects all movements for these totals. No percentage without positive revenue. Monthly valuation uses history through month end and turnover within that month.

## Expected calculation and worked example

At an average cost of 6, selling two units at 10 and one at 20 gives revenue 40 and profit 22, so the margin is 55.0% on −3 units issued.

## Edge cases

Check a month with receipts only or issues without known cost.

## Tests

Related suite examples: [average cost](../../../../tests/feature/inventory_test.go#L159), [negative stock](../../../../tests/feature/inventory_test.go#L211), [foreign prices](../../../../tests/feature/inventory_test.go#L567), [margin](../../../../tests/feature/inventory_test.go#L630).
