# REP-64 · Unpaid invoice net amount

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Show the unpaid share of an issued invoice in a chart that excludes VAT.

## Legal basis

This is a dashboard estimate. It does not determine VAT liability or payment allocation.

## Current implementation

[UnpaidNet](../../../../support/tax/reports/unpaid_net.go), [Chart selection](../../../../actions/dashboard.go), [Buckets](../../../../support/tax/reports/dashboard.go)

## Formula and rounding

For each eligible invoice, multiply (gross − VAT) by outstanding gross and divide by gross. Round once per invoice to the reporting currency’s minor unit, with ties away from zero. Sum by issue period. The VAT-inclusive view uses the outstanding gross directly.

## Expected calculation and worked example

A gross amount of 1,210 with VAT of 210 and a balance of 605 contributes 500.00 CZK. For gross 3, VAT 1 and balance 1 the net contribution is 1 JPY or 0.667 KWD.

## Edge cases

The chart skips nonpositive balances and issue dates outside the window. A zero denominator yields zero. The separate outstanding panel has its own document selection.

## Tests

[Currency precision and ties](../../../../support/tax/reports/unpaid_net_test.go), [Open invoice selection](../../../../tests/feature/dashboard_test.go)
