# DE-08 · Electronic delivery date and receiver

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Populate delivery details for the structured representation.

## Legal basis

[UStG § 14](https://www.gesetze-im-internet.de/ustg_1980/__14.html)(4) no. 6 concerns the actual time of supply. An export declaration under [§ 6](https://www.gesetze-im-internet.de/ustg_1980/__6.html) does not identify a ship-to address. [UStDV § 31(4)](https://www.gesetze-im-internet.de/ustdv_1980/__31.html) permits the calendar month. The app uses a day. Confirm the fallback before issue.

## Current implementation

[Printed dates](../../../../../support/documents/page.go) · [xinvoice.go](../../../../../support/tax/countries/de/xinvoice/xinvoice.go) · [invoice_exports.go](../../../../../actions/invoice_exports.go)

## Formula and rounding

For a customer, use the operation date if present and the issue date otherwise. The German VAT payer’s ordinary invoice and correction print the same fallback in both date layouts in every document language. Estimates and proformas do not acquire a supply date from this fallback. For invoices without export lines, copy the buyer name and addresses into the delivery party and omit the contact there. If any line declares an [export of goods](../vat/DE-23-export-goods-treatment.md), omit the assumed delivery party and address for the whole invoice. XRechnung UBL uses a one-day invoicing period (BT-73 and BT-74) because the GOBL XRechnung add-on requires a receiver address for a delivery object. ZUGFeRD CII uses the actual delivery event (BT-72) without a ship-to party. Calendar dates are used directly.

## Expected calculation and worked example

An invoice issued on 1 December 2026 for delivery on 30 November carries 20261130 in CII. For an export, the UBL period starts and ends on 2026-11-30. Without a separate operation date it carries 20261201.

## Edge cases

A missing customer skips this step. If supply took place earlier, enter the actual date. A buyer address alone cannot establish the real delivery destination.

## Tests

[German completeness scenarios](../../../../../support/documents/german_completeness_test.go) · [xinvoice_test.go](../../../../../support/tax/countries/de/xinvoice/xinvoice_test.go) · [Export delivery dates](../../../../../support/documents/german_export_test.go)
