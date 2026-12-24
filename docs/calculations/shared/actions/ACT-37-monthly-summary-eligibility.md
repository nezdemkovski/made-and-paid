# ACT-37 · Monthly summary eligibility

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Wait for all visible companies to enter the reporting month.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[SendMonthlySummaries](../../../../actions/notifications.go#L256), [sendMonthlySummary](../../../../actions/notifications.go#L279)

## Formula and rounding

Monthly summary candidates use the month of tomorrow UTC, then the first accepted membership’s local month. Require creation before month start and no processing yet this month. Wait until every report-visible company reaches that month. An explicit date overrides the clock and disables the wait.

## Expected calculation and worked example

When one visible company has reached May 1 while another is still on April 30, the May run waits.

## Edge cases

An explicit date disables the wait.

## Tests

See [notifications](../../../../tests/feature/notifications_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
