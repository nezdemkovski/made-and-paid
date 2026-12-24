# DE-22 · Intra-community goods treatment

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Partial

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026

## Purpose

Reserve the intra-Community exemption for a declared movement of goods.

## Legal basis

[UStG § 4](https://www.gesetze-im-internet.de/ustg_1980/__4.html) no. 1(b), [UStG § 6a](https://www.gesetze-im-internet.de/ustg_1980/__6a.html), [UStG § 14a](https://www.gesetze-im-internet.de/ustg_1980/__14a.html)(3) and [UStG § 3](https://www.gesetze-im-internet.de/ustg_1980/__3.html) govern exemption, movement, invoice details and place of supply. Review covers ordinary business sales in December 2026.

## Current implementation

[invoice_build.go](../../../../../actions/invoice_build.go) · [gobl.go](../../../../../support/documents/gobl.go) · [de.go](../../../../../support/tax/countries/de/de.go) · [invoice-form.tsx](../../../../../resources/js/features/invoices/components/invoice-form.tsx) · [lines-editor.tsx](../../../../../resources/js/features/invoices/components/lines-editor.tsx) · [shared.ts](../../../../../resources/js/types/shared.ts) · [profile.go](../../../../../support/tax/country/profile.go) · [supply_notes.go](../../../../../support/documents/supply_notes.go) · [country.go](../../../../../support/tax/country/country.go) · [page.go](../../../../../support/documents/page.go)

## Formula and rounding

For a German issuer, use the tax point, falling back to the issue date, to check EU membership. The supported case requires a foreign EU buyer and a parsed VAT number issued in another EU country. Issuance checks VAT-payer status, no reverse charge, zero line rate and a matching explicit treatment. GOBL receives the intra-community key with VATEX-EU-IC. The printed note identifies the exemption. No amount is rounded by this decision.

## Expected calculation and worked example

A German supplier invoices an Austrian business for EUR 100. Selecting 0% alone leaves the exemption unspecified. Declaring an eligible intra-Community delivery of goods adds the exemption key without changing the amount.

## Edge cases

The app uses customer country as a proxy for destination. It cannot establish actual movement, acquisition taxation, active registration or recapitulative reporting. Review special territories and triangular transactions separately. A German VAT number on an Austrian customer does not qualify.

## Tests

[german_vat_test.go](../../../../../support/documents/german_vat_test.go) covers unmarked lines, missing identifiers, German and British identifiers on an Austrian buyer, explicit treatment and the German printed note.
