# REP-54 · Movement quantity and batch bounds

[Register](../../README.md) · [Shared / inventory](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Reject undersized stock movements and oversized batches before posting.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[single](../../../../actions/inventory_moves.go#L81), [line](../../../../actions/inventory_moves.go#L100), [batch](../../../../actions/inventory_moves.go#L119), [edit](../../../../actions/inventory_move_changes.go#L28)

## Formula and rounding

The quantity on a single movement, each batch line and a movement edit must be at least 0.001 before direction is applied. A batch requires 1 through 200 lines. These are input bounds with no rounding.

## Expected calculation and worked example

A batch of 200 lines at 0.001 each passes both bounds. Adding a 201st line fails the batch limit.

## Edge cases

A quantity of 0.0009 fails the minimum. The lower bound alone does not impose a maximum number of decimal places.

## Tests

Related scenarios in [inventory](../../../../tests/feature/inventory_test.go#L485). Exact boundary coverage has not been established.
