# REP-62 · Monthly goal storage and precision

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Save only meaningful monthly plans and reject amounts that lose precision.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[GoalsForm](../../../../actions/reports.go#L189), [SaveGoals](../../../../actions/report_goals.go#L87), [GoalsOf](../../../../actions/report_goals.go#L52), [FitsCurrency](../../../../support/money/money.go#L57)

## Formula and rounding

Accept up to 12 rows, numbered 1 through 12, with nonnegative income and expense plans. Reject a plan that repeats a month, including when every amount is zero. Within one transaction replace the selected company year and update its goal basis. Reject values exceeding 12 whole digits or issuer currency precision after stripping trailing zeros. Store currency-scaled values and trim notes. Skip a row only when both amounts are zero and the note is empty.

## Expected calculation and worked example

KWD income 0.307 and expenses 0.100 yield planned profit 0.207. In the same year, a second month with both amounts zero and a note remains stored. A third all-zero month with a blank note is omitted.

## Edge cases

A note alone does not set the planned flag. Invalid precision aborts the replacement, preserving the previous plan.

## Tests

Related scenarios in [international documents](../../../../tests/feature/international_documents_test.go#L109), [reports](../../../../tests/feature/reports_test.go#L351). Exact boundary coverage has not been established.
