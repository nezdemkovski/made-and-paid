# TAX-70 · EU invoice notes

[Register](../../../README.md) · [Czechia / VAT](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the declared supplies below

## Purpose

Use the same VAT explanation in the preview, saved invoice and printed document.

## Legal basis

For Czech issuers in 2026, [VAT Act § 29(2)(a), (c) and (e)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p29) sets the disclosure requirements. [§ 64](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p64) covers exempt intra-Community supplies and [§ 17](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p17) covers triangular trade. The note assumes the issuer has established the conditions for the declared treatment. It cannot verify transport or registration evidence.

## Current implementation

[Issuer capability](../../../../../support/tax/country/country.go) · [Czech wording selection](../../../../../support/tax/countries/cz/cz.go) · [Place and code](../../../../../support/tax/countries/cz/vat/documents.go) · [Invoice input](../../../../../actions/invoice_build.go) · [Snapshot](../../../../../support/documents/supply_notes.go)

[Preview](../../../../../actions/document_previews.go) · [Detail](../../../../../actions/invoice_details.go) · [Document page](../../../../../support/documents/page.go) · [Translation lookup](../../../../../support/documents/texts.go) · [UI wording](../../../../../resources/js/features/vat-reporting/lib/supply-note.ts) · [Form](../../../../../resources/js/features/invoices/components/invoice-form.tsx) · [Saved invoice](../../../../../resources/js/pages/Invoices/Show.tsx)

## Formula and rounding

The supplier country selects the rule. Use the tax point, falling back to the issue date. Apply the EU place test including the domestic override. Codes 0 and 1 select the exemption. Code 2 selects triangular trade with customer liability. Code 3 retains customer liability. A line explicitly classified as intra-Community goods with an EU destination and a VAT ID selects the exemption even without the reverse-charge flag. The note changes no amounts.

## Expected calculation and worked example

A Czech supplier declares goods for a German buyer under code 0. The English invoice cites Article 138. Switching the supply to code 2 adds the triangular trade disclosure and identifies the customer as liable for VAT. Changing the document language preserves the classification.

## Edge cases

Ordinary reverse charge remains the fallback for an unspecified code. From 2021 a GB address alone does not establish an EU destination. An XI registration and a goods classification are required for Northern Ireland. A Czech domestic reverse-charge sale to a foreign buyer keeps the domestic treatment.

## Tests

[Printed invoice and preview in four languages](../../../../../tests/feature/invoice_pdfs_test.go) · [Tax point](../../../../../support/documents/page_test.go) · [Supply classifier](../../../../../support/tax/countries/cz/vat/documents_test.go) · [Czech cases](../../../../../support/tax/countries/cz/cz_test.go)
