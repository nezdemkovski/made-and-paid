# REP-43 · Negative stock guard

[Register](../../README.md) · [Shared / inventory](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Prevent a change from leaving a protected item with negative inventory.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[assertNotBelowZero](../../../../actions/inventory.go#L508)

## Formula and rounding

For each affected item that disallows negative stock, check the sum of all its movements.

## Expected calculation and worked example

With three units available, a proposed issue of four leaves −1, so the protected item fails the check.

## Edge cases

Check an issue of exactly three and a second affected item with different settings.

## Tests

Related suite examples: [average cost](../../../../tests/feature/inventory_test.go#L159), [negative stock](../../../../tests/feature/inventory_test.go#L211), [foreign prices](../../../../tests/feature/inventory_test.go#L567), [margin](../../../../tests/feature/inventory_test.go#L630).
