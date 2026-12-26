# DE-22 · Intra-community goods treatment

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026

## Purpose

Reserve the intra-Community exemption for a declared movement of goods.

## Legal basis

For ordinary goods dispatched from Germany in December 2026, [UStG § 4 no. 1(b)](https://www.gesetze-im-internet.de/ustg_1980/__4.html), [§ 6a](https://www.gesetze-im-internet.de/ustg_1980/__6a.html) and [VAT Directive Article 138](https://eur-lex.europa.eu/legal-content/EN/TXT/HTML/?uri=CELEX%3A02006L0112-20250414) require movement to another Member State, an eligible buyer, acquisition subject to VAT there and a valid VAT ID communicated by the buyer and issued by a Member State other than Germany. The VAT ID issuing state need not match the customer's billing address. Check the recapitulative statement under [§ 18a](https://www.gesetze-im-internet.de/ustg_1980/__18a.html). Missing or incorrect reporting can defeat the exemption.

[§ 14a(3)](https://www.gesetze-im-internet.de/ustg_1980/__14a.html) requires both VAT IDs and issuance by the fifteenth day of the month after supply. A Steuernummer alone does not satisfy this invoice requirement. [§ 14(4) no. 8](https://www.gesetze-im-internet.de/ustg_1980/__14.html) requires an exemption notice.

[UStG § 30](https://www.gesetze-im-internet.de/ustg_1980/__30.html) treats Northern Ireland as EU territory for goods supplied after 31 December 2020 and recognises XI VAT IDs. [HMRC guidance](https://www.gov.uk/hmrc-internal-manuals/vat-northern-ireland-and-the-eu/vatnieu2100) explains the XI prefix on the UK VAT registration number. This exception does not extend to services.

Keep transport evidence. [UStDV § 17a](https://www.gesetze-im-internet.de/ustdv_1980/__17a.html) and [Implementing Regulation Article 45a](https://eur-lex.europa.eu/eli/reg_impl/2011/282/2022-07-01/eng) provide a rebuttable presumption using specified independent, consistent documents. Where that presumption does not apply, [§ 17b](https://www.gesetze-im-internet.de/ustdv_1980/__17b.html) allows other proof, including an invoice copy and confirmation of arrival. [§ 17d](https://www.gesetze-im-internet.de/ustdv_1980/__17d.html) requires supporting book records, including the buyer's foreign VAT ID.

[EN 16931 rule BR-IC-12](https://docs.peppol.eu/poac/eu/pint-eu/trn-invoice/rule/BR-IC-12/) requires a nonblank delivery country for category K.

## Current implementation

[Identifier checks](../../../../../support/tax/countries/de/cross_border.go) · [VAT parsing](../../../../../support/registries/vatno.go) · [invoice_build.go](../../../../../actions/invoice_build.go) · [gobl.go](../../../../../support/documents/gobl.go) · [de.go](../../../../../support/tax/countries/de/de.go) · [invoice-form.tsx](../../../../../resources/js/features/invoices/components/invoice-form.tsx) · [lines-editor.tsx](../../../../../resources/js/features/invoices/components/lines-editor.tsx) · [shared.ts](../../../../../resources/js/types/shared.ts) · [profile.go](../../../../../support/tax/country/profile.go) · [supply_notes.go](../../../../../support/documents/supply_notes.go) · [country.go](../../../../../support/tax/country/country.go) · [page.go](../../../../../support/documents/page.go)

[Structured export](../../../../../support/documents/formats.go) · [Delivery details](../../../../../support/tax/countries/de/xinvoice/xinvoice.go)

## Formula and rounding

Use the supply date, falling back to issue date, for EU membership. Require a German issuer registered for VAT, a German seller VAT ID, an EU customer outside Germany and a parseable VAT ID from another Member State. For a UK customer from 1 January 2021, require an explicit XI prefix and check the underlying registration number with GOBL's UK rules. Preserve XI on the invoice. A GB prefix or a bare UK number cannot trigger this exception. Issuance and active recurring templates reject a conflicting declaration. The seller must explicitly select intra-Community goods on a zero-rate line without reverse charge. GOBL applies category K and VATEX-EU-IC. The printed note identifies the exemption. German XRechnung, ZUGFeRD and Peppol UBL carry the customer destination for this supported scenario. Check that the goods actually arrive there. Split exports and intra-Community consignments as explained in [DE-23](DE-23-export-goods-treatment.md). This classification adds no rounding.

## Expected calculation and worked example

A German VAT payer supplies a EUR 100 lamp to an Austrian business on 1 December 2026. With eligible transport to Vienna and both IDs, an explicitly exempt line yields EUR 0 VAT and EUR 100 due. The invoice deadline is 15 January 2027. Removing only the seller VAT ID while keeping the Steuernummer blocks issue and schedule activation. Selecting 0% alone leaves the exemption unspecified.

## Edge cases

The app uses customer country as a proxy for destination. Independently confirm shipment, buyer status, acquisition taxation and registration at supply, for example through [VIES](https://ec.europa.eu/taxation_customs/vies/?lang=en). Retain the validation result and transport records and check the statement and invoice deadline separately. The identifier parser cannot establish those facts. The ordinary EU country check does not cover every territory. For a UK customer, confirm that goods actually reach Northern Ireland. A billing address and XI registration alone cannot establish that destination. Assess triangular supplies and new vehicles separately.

## Tests

[Peppol delivery location and mixed destination refusal](../../../../../support/documents/german_completeness_test.go) · [Line classification and print](../../../../../support/documents/german_vat_test.go) · [Seller VAT ID, XI transition, Austrian and Northern Irish XRechnung and ZUGFeRD fields](../../../../../support/documents/german_eu_test.go) · [Invoice issue and recurring activation](../../../../../tests/feature/german_eu_test.go). Synthetic IDs exercise local parsing only. No live VIES or recapitulative statement submission is involved.
