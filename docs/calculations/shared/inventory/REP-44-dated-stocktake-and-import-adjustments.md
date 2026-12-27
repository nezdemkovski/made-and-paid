# REP-44 · Dated stocktake and import adjustments

[Register](../../README.md) · [Shared / inventory](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Reconcile an imported count against recorded stock without duplicating quantity.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[stockLevelsOn](../../../../actions/inventory_exchange.go#L39), [saveInventoryRows](../../../../actions/inventory_exchange.go#L273)

## Formula and rounding

A snapshot sums movements through the selected date. Importing an existing SKU posts the entered quantity less current stock. Positive differences use purchase price or zero, negative differences use retail price. Equal quantities create no movement.

## Expected calculation and worked example

An existing SKU with eight units and an imported count of 11 gets a receipt of three at the purchase price.

## Edge cases

Check an unchanged count and a snapshot before a later movement.

## Tests

Related scenarios include [dated stocktake](../../../../tests/feature/exchange_test.go#L151) and [correcting movements](../../../../tests/feature/exchange_test.go#L182).
