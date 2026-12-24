# REP-56 · Inventory suggestion prices by document and currency

[Register](../../README.md) · [Shared / inventory](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Offer the most relevant catalogue price when adding a document line.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[InventorySuggestionsOf](../../../../actions/inventory_moves.go#L525), [documentLookup](../../../../handlers/documentforms/documentforms.go#L93), [limit](../../../../actions/inventory_moves.go#L33)

## Formula and rounding

Take up to 15 active company items ordered by lowercase name then ID after matching document context and search text. Start with retail price for sales or purchase price, defaulting to zero, for expenses. For a requested foreign currency, each matching foreign retail price overrides the value, including on an expense. The final match wins. No conversion or rounding occurs here.

## Expected calculation and worked example

A CZK item has purchase price 100, retail price 200 and a EUR retail price of 8.50. A domestic expense suggests 100. A EUR expense suggests 8.50 and marks the price as defined for EUR.

## Edge cases

If no foreign price matches, the local number remains with unit_price_defined_for_currency false. Only stock items include a quantity, summed across all movements.

## Tests

Related scenarios in [inventory](../../../../tests/feature/inventory_test.go#L335). Exact boundary coverage has not been established.
