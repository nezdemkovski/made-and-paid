# DE-31 · Qualifying receipts

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Partial

**Last verified** 24 December 2026 for ordinary 2025 and 2026 receipts

**Code reviewed** 25 December 2026

## Purpose

Trace small business progress to cash received across calendar years.

## Legal basis

[UStG § 19](https://www.gesetze-im-internet.de/ustg_1980/__19.html) and [BMF guidance, section 19.2](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Umsatzsteuer/Umsatzsteuer-Anwendungserlass/2025-03-18-sonderregelung-kleinunternehmer.pdf?__blob=publicationFile&v=3) define total turnover, exclusions and collection timing.

## Current implementation

[Worksheet](../../../../../support/tax/countries/de/vatreport/report.go) · [Account and dates](../../../../../actions/german_vat.go) · [Sales and advances](../../../../../support/tax/countries/de/vatreport/sales.go) · [Exclusion](../../../../../actions/invoice_build.go) · [Invoice editor](../../../../../resources/js/features/invoices/components/invoice-form.tsx)

The VAT and turnover worksheets read live invoices, their qualifying payments and any eligible purchases in one PostgreSQL statement. They see the same statement snapshot, including writes already made in a surrounding transaction. A later payment commit appears on refresh.

## Formula and rounding

For each live invoice allocate the stored EUR net base to cumulative receipts as a share of the payable amount. Subtract the preceding rounded allocation at each step. Include signed refunds. Use the advance tax document where present and omit its linked proforma payment. Exclude explicitly marked documents and foreign reverse-charge services. Order receipts by day then invoice ID. Count both recorded payments and advance tax documents only through today in the company time zone.

## Expected calculation and worked example

Collect EUR 90,000, sell a fixed asset for EUR 20,000 marked excluded, then collect EUR 10,001. Qualifying turnover is EUR 100,001. The last receipt identifies the crossing.

## Edge cases

Use the supplier VAT status saved when an invoice was issued to validate its turnover exclusion during edits. A later registration leaves an excluded sale outside turnover when the owner edits its note.

A negative receipt on a negative invoice reduces turnover unless that document is explicitly excluded. A refund for an excluded sale needs its own exclusion. The existing [correction workflow](../../../../../actions/invoice_settlements.go) requires VAT payer status. Determine the legally appropriate document separately. Classify fixed assets, exempt activities, place of supply and mixed invoices before relying on the estimate. The exclusion applies to a whole document. Separate mixed activities. The app cannot verify same-day cash order, off-platform receipts or margin schemes. The two-year comparison depends on complete history.

## Tests

[Signed refunds and exclusions](../../../../../tests/feature/german_accounting_test.go) · [PostgreSQL examples](../../../../../tests/feature/german_vat_report_test.go) · [Thresholds, timing and corrections](../../../../../support/tax/countries/de/vatreport/report_test.go)
