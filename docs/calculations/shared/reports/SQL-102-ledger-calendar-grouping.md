# SQL-102 · Ledger grouping by calendar date

[Register](../../README.md) · [Reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 at `8e85d69`

## Purpose

Keep daily and monthly ledger totals aligned with the individual entries for the selected date range.

## Legal basis

Calendar aggregation is a reporting choice. The [report basis](REP-01-report-date-and-vat-basis.md) determines the underlying figures.

## Current implementation

[Ledger selection](../../../../actions/report_ledger.go#L67) routes [document amounts](../../../../support/reportquery/amounts.go) and [payment amounts](../../../../support/reportquery/payments.go) through the [date and grouping expressions](../../../../support/reportquery/ledger.go#L25). For net and VAT-only payments, [payment allocation](../../../../actions/report_payments.go#L42) precedes [addition of adjacent entries with the same date key](../../../../support/tax/reports/payments.go#L49).

## Formula and rounding

Use issue date for issued documents, supply date falling back to issue date for taxable reports, and payment date for receipts and disbursements. Select both endpoints inclusively before assigning keys. Individual entries keep their dates. Daily totals use the calendar date and monthly totals use the first day of the month. PostgreSQL sums the signed numeric amounts by key for documents and gross payments. Grouping adds no rounding step.

## Expected calculation and worked example

On 1 March net sales of 100 and a correction of −10 give 90. Another 10 on 2 March gives a monthly total of 100 keyed to 1 March. A range starting 2 March includes only 10, still keyed to 1 March.

## Edge cases

Empty groups produce no SQL row. The chart supplies its own [period keys](REP-65-dashboard-period-keys.md). Net payment allocation retains earlier payments for the cumulative calculation before filtering the visible range. The application adds the resulting shares by date after the split.

## Tests

[Signed daily totals and ranking parity](../../../../tests/feature/report_amounts_test.go#L134) and [payments before the selected window](../../../../tests/feature/report_amounts_test.go#L108) cover aggregation and allocation. [Dashboard queries](../../../../tests/feature/dashboard_queries_test.go) exercise chart reporting.
