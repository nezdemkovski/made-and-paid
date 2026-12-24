# ACT-38 · Monthly summary amounts

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Report the previous month's net activity per company.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[monthly report](../../../../actions/notifications.go#L298)

## Formula and rounding

Monthly mail shows previous calendar month income, expenses and result per authorized company using issue date and excluding VAT even for non-payers. Keep company currencies separate. No visible companies still marks the month processed.

## Expected calculation and worked example

For May delivery, April net income 800 and expenses 300 give a result of 500.

## Edge cases

Do not add companies using different currencies.

## Tests

See [notifications](../../../../tests/feature/notifications_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
