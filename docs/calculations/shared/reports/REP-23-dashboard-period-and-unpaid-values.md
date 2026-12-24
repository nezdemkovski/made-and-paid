# REP-23 · Dashboard period and unpaid values

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Show recent results alongside the net amount still outstanding.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[DashboardChartOf](../../../../actions/dashboard.go#L244), [unpaidInvoiceEntries](../../../../actions/dashboard.go#L209), [Buckets](../../../../support/tax/reports/dashboard.go#L20)

## Formula and rounding

Use the [six period keys](REP-65-dashboard-period-keys.md) through the current period. Round income and expenses separately, then subtract for profit. The unpaid chart takes positive remaining_local on open and sent invoices and corrections by issue date. Calculate the [unpaid net amount](REP-64-unpaid-invoice-net-amount.md) per invoice at the reporting currency precision.

## Expected calculation and worked example

An open invoice of 1,210 with 210 VAT and 605 remaining contributes 500 to the net unpaid series in its issue period.

## Edge cases

Check a fully paid invoice and an open negative balance.

## Tests

Direct coverage in [dashboard buckets](../../../../support/tax/reports/dashboard_test.go#L5).

See [dashboard](../../../../tests/feature/dashboard_test.go) for the related workflow. The [net amount tests](../../../../support/tax/reports/unpaid_net_test.go) cover the example and currency rounding.
