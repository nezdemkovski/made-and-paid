# DOC-35 · Invoice payment percentage

[Register](../../README.md) · [Shared / payments](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Reserve 100% for fully covered positive amounts.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[source](../../../../database/migrations/2026_12_20_000003_keep_paid_percent_below_full_while_owed.go#L12)

## Formula and rounding

P is the [sum of payments](DOC-32-booked-payment-total.md). D is total less advances.

Paid percentage is zero for D ≤ 0. For positive D with zero remaining it is 100. Otherwise return zero for P ≤ 0, or floor(100 × P / D) clamped to 1…99 for positive P.

## Expected calculation and worked example

A payment of 99.99 against 100.00 leaves 0.01 outstanding and shows 99%.

## Edge cases

Check that paying 0.01 against 100.00 shows 1%.

## Tests

Related scenarios: [test](../../../../tests/feature/invoice_payments_test.go#L61).
