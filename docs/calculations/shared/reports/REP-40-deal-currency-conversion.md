# REP-40 · Deal currency conversion

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Store a deal amount in source and local currencies at their respective precision.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[dealAmounts](../../../../actions/deals.go#L469), [LocalDealAmount](../../../../support/tax/reports/conversion.go#L28)

## Formula and rounding

Missing deal amounts stay empty. Otherwise round to source currency precision, multiply by the exchange rate at six decimals and round to local currency precision.

## Expected calculation and worked example

EUR 12.34 at 25.123456 CZK per euro gives 310.02344704 CZK before rounding and 310.02 afterward.

## Edge cases

Check an absent deal amount remains absent.

## Tests

Direct coverage in [preserved deal precision](../../../../support/tax/reports/conversion_test.go#L24).

See [deals](../../../../tests/feature/deals_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
