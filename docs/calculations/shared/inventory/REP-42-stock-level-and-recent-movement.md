# REP-42 · Stock level and recent movement

[Register](../../README.md) · [Shared / inventory](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Compare available stock against the minimum and summarize recent activity.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[inventoryRows](../../../../actions/inventory.go#L186)

## Formula and rounding

Stock on hand sums all movements and defaults to zero. Low stock means quantity ≤ configured minimum on a stock item. Recent receipt and issue flags use the movement sign and an inclusive lower bound of today minus 30 days. There is no upper date bound. Catalogue counts separate archived items.

## Expected calculation and worked example

Receiving 12 and issuing 7 leaves five units. With the minimum set to five, the stock item is low.

## Edge cases

Check a movement exactly 30 days ago and an archived item.

## Tests

See [list and detail after a fractional issue](../../../../tests/feature/inventory_test.go#L664).

Related scenarios include [catalogue counts](../../../../tests/feature/inventory_test.go#L294).
