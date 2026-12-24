# DOC-12 · Cross-border zero-rate classification

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026

## Purpose

Choose the tax category for a zero-rated foreign line.

## Legal basis

**Scope** Czech transactions, December 2026

[VAT Act § 64(1)](https://www.zakonyprolidi.cz/cs/2004-235#p64) requires movement of goods to another member state as well as the VAT identification and reporting conditions. [§ 66](https://www.zakonyprolidi.cz/cs/2004-235#p66) requires actual export outside the EU. The issuer now selects the treatment for each Czech zero-rate line. The application cannot verify the transport, customs evidence, registration or recapitulative statement.

The German application of the goods selector is assessed separately under [UStG § 6a](https://www.gesetze-im-internet.de/ustg_1980/__6a.html) and [§ 6](https://www.gesetze-im-internet.de/ustg_1980/__6.html). German exports can be billed domestically when the seller arranges dispatch outside the EU. The verified scope above remains Czech.

## Current implementation

[Country capabilities](../../../../support/tax/countries/cz/cz.go) · [German selection](../../../../support/tax/countries/de/de.go)

[gobl.go:174](../../../../support/documents/gobl.go#L174), [gobl.go:299](../../../../support/documents/gobl.go#L299), [lines-editor.tsx:471](../../../../resources/js/features/invoices/components/lines-editor.tsx#L471).

[Issuance guard](../../../../actions/invoice_build.go#L230)

## Formula and rounding

For a Czech issuer, assign the cross-border key only when the explicit line treatment matches the geographic candidate. Refuse issuance if the declared exemption conflicts with a positive rate, supplier status, buyer classification or reverse charge. At issue, a foreign EU buyer needs a VAT ID for intra-community treatment. A buyer outside the EU is a candidate for export. For goods, the [GFŘ transition guidance](https://financnisprava.gov.cz/assets/cs/prilohy/d-seznam-dani/Info-dopady-BREXITu-na-DPH-od-20210101.pdf) distinguishes Northern Irish XI registrations after 2020. A GB party with an XI identifier and a declared intra-community delivery can qualify. Apply the supply date when available. Without a declaration leave the line at its numeric 0%. Domestic and reverse-charge transactions skip the exemption key. German issuers select the goods treatment explicitly. Intra-Community supplies require both identifiers. An export declaration is independent of the billing country. See [DE-22](../../countries/de/vat/DE-22-intra-community-goods-treatment.md) and [DE-23](../../countries/de/vat/DE-23-export-goods-treatment.md) for limitations.

## Expected calculation and worked example

A German buyer with a VAT ID collects goods that remain in Prague. A line entered at 0% without a treatment receives no intra-community exemption. An explicitly identified intra-community delivery to that buyer receives Peppol K and VATEX-EU-IC.

## Edge cases

A zero percentage still needs a legal reason. A customer address can differ from the actual destination. Previously saved lines without treatment need review before regeneration.

## Tests

[gobl_test.go:124](../../../../support/documents/gobl_test.go#L124), [invoice_exports_test.go:101](../../../../tests/feature/invoice_exports_test.go#L101).

[Conflicting exemption rejection](../../../../tests/feature/document_amounts_regression_test.go#L127) · [Filing values](../../../../tests/feature/vat_classification_test.go#L41).
