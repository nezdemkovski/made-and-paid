# SUP-58 · Inventory period filters

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Keep full stock history while limiting movement statistics to the requested period.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[inventory.go](../../../../support/tax/inventory/inventory.go#L68), [inventory.go](../../../../support/tax/inventory/inventory.go#L94)

## Formula and rounding

An empty period-ID set includes all movements for turnover and average margin. A nonempty set filters only these statistics. Valuation always uses full supplied history and per-movement margins return in original input order.

## Expected calculation and worked example

A receipt of 10 before the period and an issue of 3 inside it give 7 on hand, zero received and −3 issued for the period.

## Edge cases

Check that an empty ID set includes all movements.

## Tests

Related scenarios: [test](../../../../support/tax/inventory/valuation_test.go#L37).
