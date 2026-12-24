# SUP-53 · Adjacent payment aggregation

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Combine signed payments for the same date before rounding.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[payments.go](../../../../support/tax/reports/payments.go#L49)

## Formula and rounding

Appending a payment combines signed amounts without rounding only when the last entry has the same date. Nonadjacent equal dates remain separate until later aggregation.

## Expected calculation and worked example

Consecutive amounts 10.005 and −0.002 on 6 May combine into 10.003.

## Edge cases

Insert a 7 May entry between those payments and check they stay separate at this stage.

## Tests

Related scenarios: [test](../../../../support/tax/reports/payments_test.go#L5).
