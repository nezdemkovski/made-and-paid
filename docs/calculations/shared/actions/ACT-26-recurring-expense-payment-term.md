# ACT-26 · Recurring expense payment term

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Preserve a nonnegative delay between issue and payment.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[expense prefill](../../../../actions/expense_generator_values.go#L91)

## Formula and rounding

Prefilling a recurring expense from an expense uses max(0, due date − issue date) in days. Retain the default term if due date is missing.

## Expected calculation and worked example

Issue on March 2 and due on March 12 yields 10 days.

## Edge cases

A due date before issue yields zero days.

## Tests

See [expense generators](../../../../tests/feature/expense_generators_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
