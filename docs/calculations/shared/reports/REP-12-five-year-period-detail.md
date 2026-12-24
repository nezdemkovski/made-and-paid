# REP-12 · Five-year period detail

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Compare the same calendar slice across five years.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[PeriodReport](../../../../support/tax/reports/period_report.go#L26), [periodKey](../../../../support/tax/reports/periods.go#L122)

## Formula and rounding

Period detail sums entries from the first through the last day and shows the same period for five years including the selected year. Clamp month to 1–12 and quarter to 1–4.

## Expected calculation and worked example

Selecting February 2026 shows February 2022 through February 2026, including 29 February 2024 in the 2024 total.

## Edge cases

Check out-of-range month and quarter numbers at the calculation boundary.

## Tests

Direct coverage in [period detail](../../../../support/tax/reports/period_report_test.go#L5).

Related scenarios include [five years of history](../../../../tests/feature/reports_test.go#L240).
