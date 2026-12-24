# REP-57 · Catalogue unit price precision and foreign entries

[Register](../../README.md) · [Shared / inventory](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Preserve fractional unit prices when the normal currency precision would lose digits.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[inventoryPrice](../../../../actions/inventory.go#L336), [foreignPrices](../../../../actions/inventory.go#L350), [create](../../../../actions/inventory.go#L299), [update](../../../../actions/inventory.go#L375), [priceLimit](../../../../actions/inventory.go#L116)

## Formula and rounding

If a local unit price fits the currency, rescale it to that precision. Otherwise retain the accepted decimal unchanged. A missing optional purchase price stays absent. Creation and edit forms allow up to 20 foreign retail entries and the writer drops entries with blank or local currency codes without deduplicating the rest.

## Expected calculation and worked example

With CZK local currency, purchase price 100.125 stays 100.125 while 120.5 normalizes to 120.50. A list containing EUR 8 and CZK 1 retains only EUR 8.

## Edge cases

The separate inventory price validator still limits scale. The list length limit applies before the writer filters local currency entries.

## Tests

Related scenarios in [inventory](../../../../tests/feature/inventory_test.go#L143), [inventory](../../../../tests/feature/inventory_test.go#L647). Exact boundary coverage has not been established.
