# SUP-52 · Report query windows

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Load sufficient history for visible periods and comparisons.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[windows.go](../../../../support/tax/reports/windows.go#L3), [periods.go](../../../../support/tax/reports/periods.go#L59)

## Formula and rounding

YearWindow starts one year before the first displayed period and ends on the last displayed day. PeriodWindow spans the same period five years inclusive. TagWindow starts at the first displayed period and ends on December 31. Quarter number = floor((month + 2) / 3).

## Expected calculation and worked example

For a 2026 monthly report, YearWindow covers 1 January 2025 through 31 December 2026.

## Edge cases

Check that the Q1 2026 detail window starts on 1 January 2022 and ends on 31 March 2026.

## Tests

Related scenarios: [test](../../../../support/tax/reports/windows_test.go#L25).
