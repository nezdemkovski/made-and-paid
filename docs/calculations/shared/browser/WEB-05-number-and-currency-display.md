# WEB-05 · Number and currency display

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show amounts in a form users can read and edit.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[format.ts:26](../../../../resources/js/lib/format.ts#L26), [format.ts:55](../../../../resources/js/lib/format.ts#L55)

## Formula and rounding

Extend [UI-01](../display/UI-01-money-precision.md) with the symbol from formatting zero or the currency code as fallback. General numbers use at most two fractional digits unless overridden. Inputs suppress grouping, default to zero through six places and preserve up to 20 stored fractional digits.

## Expected calculation and worked example

With two fractional places, 1234.567 displays numerically as 1234.57 before locale grouping.

## Edge cases

Check stored values with more than six decimal places.

## Tests

Related scenarios: [test](../../../../tests/e2e/tests/currency-precision.spec.ts#L60).
