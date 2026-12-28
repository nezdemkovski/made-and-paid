# DE-39 · VAT recognition dates

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Partial

**Last verified** 24 December 2026 for 2026 monthly and calendar-quarter worksheets

**Code reviewed** 27 December 2026

## Purpose

Determine when sales, receipts and refunds enter the worksheet.

## Legal basis

[UStG § 13](https://www.gesetze-im-internet.de/ustg_1980/__13.html), [§ 20](https://www.gesetze-im-internet.de/ustg_1980/__20.html) and [§ 17](https://www.gesetze-im-internet.de/ustg_1980/__17.html) cover supply, cash taxation and changes in consideration. [UStAE 17.1(2)](https://usth.bundesfinanzministerium.de/usth/2024/A-Umsatzsteuergesetz/V-Besteuerung/Paragraf-17/inhalt.html) covers agreed refunds of paid consideration. [UStG § 16(6)](https://www.gesetze-im-internet.de/ustg_1980/__16.html) sets the conversion month.

[UStAE 13.6(1), sentence 12](https://usth.bundesfinanzministerium.de/usth/2022/A-Umsatzsteuergesetz/IV-Steuer-und-Vorsteuer/Paragraf-13/ae-13-6.html) treats a set-off as payment when declared. A zero gross amount alone does not establish a declaration date.

## Current implementation

[Worksheet](../../../../../support/tax/countries/de/vatreport/report.go) · [Account and dates](../../../../../actions/german_vat.go) · [Sales and advances](../../../../../support/tax/countries/de/vatreport/sales.go)

## Formula and rounding

Under Soll, recognise domestic VAT at supply, using issue date when absent. Allocate earlier receipts at collection, leaving the residual at supply. Under authorised Ist use actual receipts. For foreign receipts and advances, allocate the foreign tax band first and divide by the [monthly quote](../../../../../support/tax/countries/de/monthly_rates.go) of the payment month, rounding to cents. With linked advance tax documents, take the remaining foreign base and VAT from the settled GOBL bands. Multiply each by the final invoice’s stored EUR-per-unit supply rate and round half away from zero to cents. This preserves the January advance at its own rate even if the supply rate changes. Allocate any additional early receipts against that residual band. The worksheet loads the quotes for its [payment months](DE-36-monthly-quote-publications.md) first. Missing or unavailable payment quotes trigger review and exclude the affected amount. The bank settlement rate serves a separate purpose. Within each document, tax band and payment month, convert the cumulative foreign allocation and round to cents. Record the change from the previous converted total for each receipt. Restart at each month boundary. Count an advance tax document once and use stored residual tax bands on the final invoice. For an untaxed proforma advance allocate the remaining share across bands and flag the allocation for review.

## Expected calculation and worked example

A EUR 119 sale has a EUR 59.50 January advance and EUR 59.50 February remainder. The worksheet shows EUR 9.50 VAT in each month. A EUR 11.90 credit issued in March and refunded in April reduces April VAT by EUR 1.90. A USD 1,173.80 net January supply received in February under Ist converts at 1.1824 USD per EUR to EUR 992.73. Box 81 takes EUR 992. Under Soll, two equal USD 1,173.80 net portions, the first covered by a January advance tax document and the second supplied in February, give EUR 1,000.00 and EUR 992.73. The monthly whole-euro bases give EUR 190.00 and EUR 188.48 tax respectively.

For a USD 82.76 net sale with USD 15.72 VAT and a USD 49.24 January payment, subtract the allocated USD 41.38 net and USD 7.86 VAT before conversion. At the February supply rate of 1.1824 USD per EUR, the remaining USD 41.38 rounds to EUR 35.00. Box 81 takes EUR 35 and tax is EUR 6.65. Prorating the rounded EUR 69.99 would lose a cent from the base and a whole euro from box 81. A missing supply rate on a foreign balance requires review.

Under Ist, January receipts of USD 101, USD 123 and USD 1,172.82 settle a USD 1,173.80 net sale plus USD 223.02 VAT. At 1.1738 USD per EUR the base totals EUR 1,000.00 and box 81 yields EUR 190.00 VAT in either order.

A return of EUR 107 net at 19% reverses EUR 20.33 VAT. Its replacement costs EUR 119 net at 7% and adds EUR 8.33 VAT. The gross amounts cancel, yet the VAT difference is EUR −12.00. Soll includes the two bands and flags the period. Ist lists both bands for review in the issue month and leaves them out of automatic totals. Check the original transaction and any set-off declaration before assigning the adjustment to a period.

## Edge cases

Confirm authorisation and any accounting-method change. Reconcile overpayments and mixed advances. Check the effective date of each correction. For domestic negative taxable corrections, both methods use the signed amount actually refunded on each repayment date. Soll flags the issue period for review and leaves unresolved credit out of the totals. Confirm unpaid price reductions, offsets, corrections of foreign transactions and their original exchange rates separately. A retrospective error can require amendment of the original period. Cancelled or trashed working documents are excluded, so check prior filings and replacements.

## Tests

[Thresholds, timing and corrections](../../../../../support/tax/countries/de/vatreport/report_test.go)
