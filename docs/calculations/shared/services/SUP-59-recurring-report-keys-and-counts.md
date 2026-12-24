# SUP-59 · Recurring report keys and counts

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Combine occurrence counts and values by period across plans.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[recurring.go](../../../../support/tax/reports/recurring.go#L25)

## Formula and rounding

Recurring totals sum occurrence counts across plans by key. Only supplied keys appear, sorted lexically, including explicitly supplied zero counts. Round net and gross only after aggregation under [REP-28](../reports/REP-28-recurring-plan-totals.md).

## Expected calculation and worked example

Two occurrences at 100 net and three at 50 net in May give 5 occurrences and 350 net for May.

## Edge cases

Check that a supplied zero-count period appears while an absent period does not.

## Tests

Related workflow: [generators_test.go](../../../../tests/feature/generators_test.go). Coverage of the exact example and boundary above has not been established.
