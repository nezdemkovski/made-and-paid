# DE-26 · German correction direction

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 26 December 2026

## Purpose

Carry the signed effect of an adjustment through German invoices, structured credit and debit notes, and incoming expense prefills. Identify the original invoice on the printed correction.

## Legal basis

[UStDV § 31(5)](https://www.gesetze-im-internet.de/ustdv_1980/__31.html) requires a correction of missing or incorrect particulars to refer specifically and unambiguously to the invoice being corrected. [UStG § 14](https://www.gesetze-im-internet.de/ustg_1980/__14.html) distinguishes recipient-issued self-billing. Here the seller issues the correction. The printed German title is Korrekturrechnung. The app does not issue self-billing agreements.

The [Peppol credit note and negative invoice conventions](https://docs.peppol.eu/poac/eu/pint-eu/bis/) define the sign of a credit relative to the original. [UNCL1001 invoice type codes](https://docs.peppol.eu/poac/eu/pint-eu/trn-invoice/codelist/UNCL1001-inv/) distinguish additional debits from corrected replacement invoices. These are format decisions. This review covers the 2026 German seller workflow for correcting a positive invoice. It does not determine the reporting period of a VAT adjustment.

## Current implementation

[Original invoice identity](../../../../../actions/invoice_build.go) · [Correction eligibility](../../../../../actions/invoice_settlements.go) · [Scoped original invoice](../../../../../actions/invoice_pdfs.go) · [Printed reference](../../../../../support/documents/page.go) · [GOBL type and preceding invoice](../../../../../support/documents/gobl.go) · [Credit normalization](../../../../../support/tax/peppol/peppol.go) · [German export](../../../../../support/tax/countries/de/xinvoice/xinvoice.go) · [German import](../../../../../support/tax/countries/de/xinvoice/read.go)

## Formula and rounding

For an issued correction, require the original in the same company and a reason. Print its number and issue date separately from the correction reason. Once a German correction has been issued, the original keeps that number and date even while the correction is in the trash. A draft alone does not lock them. The XML carries the preceding invoice reference. [DOC-21](../../../shared/documents/DOC-21-correction-direction.md) chooses direction from the GOBL total including tax before payment. The app keeps the signed change. When writing a negative or zero-gross correction as type 381, GOBL inverts the invoice once, including quantities and adjustments. If payable rounding exists, remove it before inversion, then restore its opposite sign and recalculate. An increase uses type 383 and retains its positive amounts.

On import, negate the credit's comparison total, VAT and line quantities once. Preserve the unit price and percentage. A debit retains its original signs. The mapping adds no rounding.

## Expected calculation and worked example

A reduction of ten units at EUR 180 with 19% VAT reduces the original by EUR 1,800 net plus EUR 342 VAT. The app shows −2,142.00. The structured credit has quantity 10 and gross 2,142.00. Importing it as a received expense restores quantity −10, VAT −342.00 and gross −2,142.00. A surcharge of the same size has gross 2,142.00 in all three views.

## Edge cases

Returning one item at EUR 107 net with 19% VAT and adding one at EUR 119 net with 7% VAT gives equal gross amounts of EUR 127.33. The adjustment is EUR 12 net and −12 VAT. Both exports carry −12 net and 12 VAT. Import restores quantities −1 and 1 and VAT of −12 even though the balance is zero.

GOBL's built-in German correction generator offers credits. The app also builds explicit debit adjustments. KoSIT reports a BR-DE-17 recommendation for code 383. Confirm recipient acceptance before sending an increase. A full replacement, self-billing, crediting a negative invoice and administrative cancellation require separate assessment. Retain the original and the issued correction together. [DE-15](DE-15-received-line-quantities-and-rates.md) explains the limits of prefilling charges and discounts.

## Tests

[Original invoice on the printed document and XRechnung](../../../../../tests/feature/german_completeness_test.go) · [All document languages and UBL/CII credit and debit round trips](../../../../../support/documents/german_completeness_test.go) · [Rounding and paid credit cases](../../../../../support/tax/peppol/peppol_test.go)
