# DE-32 · VAT recognition dates

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Partial

**Last verified** 24 December 2026 for 2026 monthly and calendar-quarter worksheets

**Code reviewed** 24 December 2026

## Purpose

Determine when sales, receipts and refunds enter the worksheet.

## Legal basis

[UStG § 13](https://www.gesetze-im-internet.de/ustg_1980/__13.html), [§ 20](https://www.gesetze-im-internet.de/ustg_1980/__20.html) and [§ 17](https://www.gesetze-im-internet.de/ustg_1980/__17.html) cover supply, cash taxation and changes in consideration.

## Current implementation

[Worksheet](../../../../../support/tax/countries/de/vatreport/report.go) · [Account and dates](../../../../../actions/german_vat.go) · [Sales and advances](../../../../../support/tax/countries/de/vatreport/sales.go)

## Formula and rounding

Under Soll, recognise domestic VAT at supply, using issue date when absent. Allocate earlier receipts at collection, leaving the residual at supply. Under authorised Ist use actual receipts. Take the difference between successive cumulative allocations rounded to cents. Count an advance tax document once and use stored residual tax bands on the final invoice. For an untaxed proforma advance allocate the remaining share across bands and flag the allocation for review.

## Expected calculation and worked example

A EUR 119 sale has a EUR 59.50 January advance and EUR 59.50 February remainder. The worksheet shows EUR 9.50 VAT in each month. A EUR 11.90 credit refunded in March reduces March VAT by EUR 1.90.

## Edge cases

Confirm authorisation and any accounting-method change. Reconcile overpayments and mixed advances. Check the effective date of each correction. The worksheet proposes issue date under Soll or refund under Ist. A retrospective error can require amendment of the original period. Cancelled or trashed working documents are excluded, so check prior filings and replacements.

## Tests

[PostgreSQL examples](../../../../../tests/feature/german_vat_report_test.go) · [Thresholds, timing and corrections](../../../../../support/tax/countries/de/vatreport/report_test.go)
