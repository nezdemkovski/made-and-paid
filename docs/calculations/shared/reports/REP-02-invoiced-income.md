# REP-02 · Invoiced income

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Distinguish total revenue from its VAT component.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[incomeEntries](../../../../actions/report_ledger.go#L69), [invoiceAmounts](../../../../support/reportquery/amounts.go#L10), [VAT after advances](../../../../support/reportquery/amounts.go#L16)

## Formula and rounding

Income includes live, non-cancelled invoices and corrections. Gross uses total_local, net subtracts vat_total_local. VAT-only document reports also include tax documents and sum VAT after advances when rows exist, otherwise the full VAT.

## Expected calculation and worked example

A live invoice for 1,210 including 210 VAT and a correction of −121 including −21 VAT yield 1,089 gross and 900 net.

## Edge cases

Check a VAT-only report with tax rows after advances.

## Tests

See [VAT rows after advances and empty-row fallbacks](../../../../tests/feature/report_amounts_test.go#L66).

See [net sales, corrections and grouped totals](../../../../tests/feature/report_amounts_test.go#L134).

Related suite examples: [payment currencies](../../../../tests/feature/reports_test.go#L80), [ordering](../../../../tests/feature/reports_test.go#L505), [year boundaries](../../../../tests/feature/reports_test.go#L557), [advances](../../../../tests/feature/reports_test.go#L582).
