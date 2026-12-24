# ACT-43 · Document export amounts

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Preserve both stored currency representations.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[invoice table](../../../../actions/exports.go#L562), [expense table](../../../../actions/exports.go#L782)

## Formula and rounding

Invoice and expense tables export stored subtotal, VAT and total independently in both document and local currencies, along with the exchange rate. Invoice tables additionally export remaining in document currency and status as of today.

## Expected calculation and worked example

An invoice with EUR 100 net, 21 VAT and 121 total at 25 CZK per EUR and stored CZK values 2500, 525 and 3025 exports both sets.

## Edge cases

Use the saved local totals even if recalculation would differ.

## Tests

See [exports](../../../../tests/feature/exports_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
