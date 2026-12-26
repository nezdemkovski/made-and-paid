# DE-23 · Export goods treatment

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Verified

**Last verified** 24 December 2026 for German invoice classification and output given the seller's declaration

**Code reviewed** 24 December 2026

## Purpose

Carry a German seller's declared export of goods into the VAT calculation, printed invoice and electronic invoice. Keep the buyer's billing address separate from the destination of the goods.

## Legal basis

[UStG § 4 no. 1(a)](https://www.gesetze-im-internet.de/ustg_1980/__4.html) exempts qualifying exports. Under [UStG § 6(1) nos. 1–2 and (2)](https://www.gesetze-im-internet.de/ustg_1980/__6.html) and [VAT Directive Article 146(1)(a)–(b)](https://eur-lex.europa.eu/legal-content/EN/TXT/HTML/?uri=CELEX%3A02006L0112-20250414), identify who arranged transport and where the goods went.

- When the supplier transports or dispatches the goods from Germany into qualifying third-country territory, the purchaser may have a German, other EU or third-country billing address.
- When the customer arranges transport, check the foreign-purchaser requirement in § 6(2) and any applicable restrictions. A domestic customer taking delivery in Germany and later exporting on its own account does not make the seller's original supply exempt merely by exporting the goods.
- [UStG § 6(4)](https://www.gesetze-im-internet.de/ustg_1980/__6.html) puts proof on the supplier. Keep [documentary evidence under UStDV § 8](https://www.gesetze-im-internet.de/ustdv_1980/__8.html) appropriate to [transport under § 9](https://www.gesetze-im-internet.de/ustdv_1980/__9.html) or [dispatch under § 10](https://www.gesetze-im-internet.de/ustdv_1980/__10.html), plus [accounting records under § 13](https://www.gesetze-im-internet.de/ustdv_1980/__13.html). For electronic customs exports the usual evidence is the customs exit confirmation or its recognised alternative. Link the evidence to the goods, buyer, export and consideration.
- [UStG § 14(4) nos. 7–8](https://www.gesetze-im-internet.de/ustg_1980/__14.html) requires a breakdown by exemption and an exemption indication. The [VATEX list](https://docs.peppol.eu/poacc/billing/3.0/2026-Q4/codelist/vatex/) pairs VATEX-EU-G with category G.

[UStG § 14(4) no. 8](https://www.gesetze-im-internet.de/ustg_1980/__14.html) requires an indication of the exemption. For separate consignments billed on the same invoice, preserve both applicable notices.

[BR-IC-12](https://docs.peppol.eu/poac/eu/pint-eu/trn-invoice/rule/BR-IC-12/) requires a delivery country for an intra-Community VAT breakdown. The app cannot assign two independent destinations in one structured invoice. Requiring separate documents in this case is a product safeguard.

## Current implementation

[Structured destination guard](../../../../../support/documents/formats.go) · [Issue validation](../../../../../actions/invoice_build.go) · [Line treatment](../../../../../resources/js/features/invoices/components/lines-editor.tsx) · [GOBL tax key](../../../../../support/documents/gobl.go) · [German module](../../../../../support/tax/countries/de/de.go) · [Printed note](../../../../../support/documents/supply_notes.go) · [Page](../../../../../support/documents/page.go) · [Electronic delivery](../../../../../support/tax/countries/de/xinvoice/xinvoice.go)

[Form and invoice notices](../../../../../resources/js/features/vat-reporting/lib/supply-note.ts) · [Notice selection](../../../../../support/tax/country/country.go)

## Formula and rounding

For an ordinary German VAT payer, select export only for a qualifying supply of goods. This explicit line declaration requires zero supplier VAT and excludes reverse charge. A zero rate or a foreign address alone never requests the export key. The classification adds no rounding. GOBL carries the exempt base and zero VAT. The German printout identifies § 4 no. 1(a). An invoice with both export and intra-Community lines prints both notices in a fixed order. The preview and issued invoice identify both treatments. When both goods treatments are present, structured export returns DOCUMENT_SPLIT_EXPORT_REQUIRED for XRechnung, ZUGFeRD and Peppol UBL in either line order. Split the consignments before issuing e-invoices. An export on its own can be represented. XRechnung UBL and ZUGFeRD CII carry category G and VATEX-EU-G. The [electronic delivery rule](../einvoicing/DE-08-electronic-delivery-date-and-receiver.md) retains the supply date and buyer address without asserting that delivery occurred at the billing address.

## Expected calculation and worked example

A German seller dispatches goods worth EUR 100 to the US in December 2026. A German company receives the bill. Given the seller's export declaration and no other amounts, the exempt base is EUR 100.00, VAT is EUR 0.00 and payment due is EUR 100.00. Billing an Austrian customer with an Austrian VAT ID instead changes none of these figures. The US destination keeps this transaction outside the intra-Community goods case.

## Edge cases

The seller must establish and retain the facts and evidence above. The app does not verify physical movement, customs exit, purchaser establishment or accounting records. If the goods stay in Germany, a US billing address alone gives no basis to select export. Services require their own place-of-supply assessment. Check special territories, Northern Ireland goods, chain transactions, vehicle equipment and personal luggage separately, including the additional conditions of § 6(1) no. 3, (3) and (3a).

## Tests

[Structured refusal and independent consignments](../../../../../support/documents/german_completeness_test.go) · [Mixed preview and issue](../../../../../tests/feature/german_eu_test.go) checks the combined notice and EUR 175 due from two consignments of EUR 100 and EUR 75. [Invoice API](../../../../../tests/feature/german_export_test.go) checks the stored treatment and rejection of charged VAT. [Billing-country matrix](../../../../../support/documents/german_export_test.go) checks the DE, AT and US cases with and without a declaration, the calculated figures and both XML payloads. [German VAT tests](../../../../../support/documents/german_vat_test.go) cover the printed exemption and incompatible intra-Community selection. These tests use synthetic declarations and do not simulate customs clearance.
