# REP-52 · Inventory cleanup counts

[Register](../../README.md) · [Shared / inventory](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show how many catalogue items were archived or deleted.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[clearItems](../../../../actions/inventory.go#L459)

## Formula and rounding

For a full cleanup, archive active items with at least one movement in the company and count the returned IDs. Delete items without movements and count the returned rows. The price-list-only branch skips archiving and deletes only price-list items. Both counts are integers.

## Expected calculation and worked example

Two active items with movement history, one already archived item with history and three items without movements give 2 newly archived and 3 deleted.

## Edge cases

A receipt and a matching issue leave zero units but still count as movement history. Repeating the full cleanup reports zero new changes.

## Tests

Related scenarios in [inventory](../../../../tests/feature/inventory_test.go#L510). Exact boundary coverage has not been established.
