# DE-32 · VAT recognition dates

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Partial

**Last verified** 24 December 2026 for 2026 monthly and calendar-quarter worksheets

**Code reviewed** 24 December 2026

## Purpose

Determine when sales, receipts and refunds enter the worksheet.

## Legal basis

[UStG § 13](https://www.gesetze-im-internet.de/ustg_1980/__13.html), [§ 20](https://www.gesetze-im-internet.de/ustg_1980/__20.html) and [§ 17](https://www.gesetze-im-internet.de/ustg_1980/__17.html) cover supply, cash taxation and changes in consideration. [UStAE 17.1(2)](https://usth.bundesfinanzministerium.de/usth/2024/A-Umsatzsteuergesetz/V-Besteuerung/Paragraf-17/inhalt.html) covers agreed refunds of paid consideration. [UStG § 16(6)](https://www.gesetze-im-internet.de/ustg_1980/__16.html) sets the conversion month.

## Current implementation

[Worksheet](../../../../../support/tax/countries/de/vatreport/report.go) · [Account and dates](../../../../../actions/german_vat.go) · [Sales and advances](../../../../../support/tax/countries/de/vatreport/sales.go)

## Formula and rounding

Under Soll, recognise domestic VAT at supply, using issue date when absent. Allocate earlier receipts at collection, leaving the residual at supply. Under authorised Ist use actual receipts. For foreign receipts and advances, allocate the foreign tax band first and divide by the [BMF quote](../../../../../support/tax/countries/de/monthly_rates.go) of the payment month, rounding to cents. The remaining Soll supply uses its proportional share of the stored local amount. Missing payment quotes trigger review and exclude the affected amount. The bank settlement rate serves a separate purpose. Take the difference between successive cumulative allocations rounded to cents. Count an advance tax document once and use stored residual tax bands on the final invoice. For an untaxed proforma advance allocate the remaining share across bands and flag the allocation for review.

## Expected calculation and worked example

A EUR 119 sale has a EUR 59.50 January advance and EUR 59.50 February remainder. The worksheet shows EUR 9.50 VAT in each month. A EUR 11.90 credit issued in March and refunded in April reduces April VAT by EUR 1.90. A USD 1,173.80 net January supply received in February under Ist converts at 1.1824 USD per EUR to EUR 992.73. Box 81 takes EUR 992.

## Edge cases

Confirm authorisation and any accounting-method change. Reconcile overpayments and mixed advances. Check the effective date of each correction. For domestic negative taxable corrections, both methods use the signed amount actually refunded on each repayment date. Soll flags the issue period for review and leaves unresolved credit out of the totals. Confirm unpaid price reductions, offsets, corrections of foreign transactions and their original exchange rates separately. A retrospective error can require amendment of the original period. Cancelled or trashed working documents are excluded, so check prior filings and replacements.

## Tests

[PostgreSQL examples](../../../../../tests/feature/german_vat_report_test.go) · [Thresholds, timing and corrections](../../../../../support/tax/countries/de/vatreport/report_test.go)
