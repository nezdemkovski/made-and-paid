# DE-24 · Reverse charge precedence

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Verified

**Last verified** 24 December 2026 for invoice treatment after the seller establishes recipient liability

**Code reviewed** 24 December 2026

## Purpose

Keep a declared reverse-charge service separate from goods exemptions and ordinary German VAT. Check the identifiers for a German supplier invoicing a business in another EU member state.

## Legal basis

[UStG § 3a(2)](https://www.gesetze-im-internet.de/ustg_1980/__3a.html) and [VAT Directive 2006/112/EC, Articles 44, 192a and 196](https://eur-lex.europa.eu/legal-content/EN/TXT/HTML/?uri=CELEX%3A02006L0112-20250414) place an ordinary B2B service at the business customer or receiving fixed establishment. The customer accounts for VAT when the supplier is not established there for that supply. Check for special place-of-supply rules first.

[UStG § 14a(1)](https://www.gesetze-im-internet.de/ustg_1980/__14a.html) and Directive Articles 222 and 226(11a) require the recipient-liability indication and, for the intra-EU service in this example, both VAT IDs and invoicing by the fifteenth day of the following month. [BMF guidance on EU invoice languages](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Umsatzsteuer/Umsatzsteuer-Anwendungserlass/2025-09-17-ausstellung-rechnungen-amtssprachen-EU.pdf?__blob=publicationFile&v=3) covers equivalent wording.

For domestic transactions, [UStG § 13b(2) and (5)](https://www.gesetze-im-internet.de/ustg_1980/__13b.html) specify supplies and recipients that qualify. Section 14a(5) requires the reverse-charge notice and excludes separate supplier VAT in those cases. A German business customer alone does not establish domestic reverse charge.

## Current implementation

[Issue and activation checks](../../../../../actions/invoice_build.go) · [EU membership and VAT IDs](../../../../../support/tax/countries/de/cross_border.go) · [GOBL invoice](../../../../../support/documents/gobl.go) · [German module](../../../../../support/tax/countries/de/de.go) · [Printed notice](../../../../../support/documents/supply_notes.go) · [German wording](../../../../../lang/de.json) · [Structured output](../../../../../support/tax/countries/de/xinvoice/xinvoice.go)

## Formula and rounding

For an eligible issuer selecting reverse charge, use the tax point, falling back to issue date, to check EU membership. For a buyer in another EU country, require a German VAT ID for the supplier and a VAT ID from another EU member state for the buyer before issuing or activating a schedule. A Steuernummer alone cannot satisfy that check.

Reject a simultaneous goods exemption selection. GOBL uses the reverse-charge tag and VAT key. Supplier VAT is zero regardless of the stored ordinary line rate. With no discounts, advances or rounding adjustment the amount due equals the net amount at currency precision. UBL and CII carry category AE, both VAT IDs and the reverse-charge reason.

## Expected calculation and worked example

A Berlin consultant supplies a Vienna business on 1 December 2026. The Austrian business receives the service in Austria and no Austrian establishment of the consultant participates. Ten hours at EUR 180 give EUR 1,800 net, EUR 0 supplier VAT and EUR 1,800 due. The German invoice states “Steuerschuldnerschaft des Leistungsempfängers (Reverse Charge).” Issue by 15 January 2027.

## Edge cases

[Implementing Regulation 282/2011, Articles 18–22 and 53](https://eur-lex.europa.eu/legal-content/EN/TXT/HTML/?uri=CELEX%3A02011R0282-20250414) explain how to establish customer status, use and the receiving or participating establishment. Retain the VAT registration check, contract, order and payment evidence. Alternative evidence while a number is pending can support customer status. It does not populate the invoice VAT ID.

The seller must confirm those facts, domestic sector-specific conditions, special service rules and the issue deadline. The application uses the customer country as a proxy and does not check live registration, enforce timely issuance or calculate destination VAT. A different receiving establishment or a non-EU supply requires separate review.

## Tests

[Issue and recurring activation](../../../../../tests/feature/german_reverse_test.go) cover a valid pair, missing supplier or buyer ID and German or non-EU buyer IDs. [Calculation and printed notice](../../../../../support/documents/german_vat_test.go) check the key and net result. [XRechnung and ZUGFeRD](../../../../../support/documents/german_reverse_test.go) check both VAT IDs, category AE, reason, tax and amount due.
