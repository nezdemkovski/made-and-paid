# SUP-56 · Missing versus zero plan adjustment

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Distinguish copied actuals from a whole-unit percentage adjustment.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[monthly.go](../../../../support/tax/reports/monthly.go#L29)

## Formula and rounding

With no adjustment percentage, retain the rounded monthly actual including its sign and cents. An explicit 0% still rounds to whole units and floors at zero. The annual total sums unadjusted rounded months in both cases.

## Expected calculation and worked example

An actual of 1,000.40 stays 1,000.40 without an adjustment. Explicit 0% gives 1,000 for the month and preserves the 1,000.40 annual actual.

## Edge cases

Check that an explicitly adjusted negative amount is floored at zero.

## Tests

Related scenarios: [test](../../../../support/tax/reports/monthly_test.go#L9).
