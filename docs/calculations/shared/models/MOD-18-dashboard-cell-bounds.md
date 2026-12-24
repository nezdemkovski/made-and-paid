# MOD-18 · Dashboard cell bounds

[Register](../../README.md) · [Shared / models](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep stored widgets within the available columns.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[DashboardCell.Rules](../../../../models/dashboard.go#L103)

## Formula and rounding

A dashboard cell can span one or two columns. Two columns force x = 0, one allows x = 0 or 1. y ranges from 0 to 120 and height from 1 to 6. These are server-side placement bounds.

## Expected calculation and worked example

A two-column widget at x = 0 fits the horizontal grid.

## Edge cases

x = 1 is invalid for width two.

## Tests

Related workflow: [dashboard_test.go](../../../../tests/feature/dashboard_test.go). Coverage of the exact example and boundary above has not been established.
