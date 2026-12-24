# DE-24 · Reverse charge precedence

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Partial

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026

## Purpose

Keep reverse-charge services separate from goods exemption decisions.

## Legal basis

[UStG § 3a](https://www.gesetze-im-internet.de/ustg_1980/__3a.html)(2) includes the general B2B service place rule and exceptions. [UStG § 13b](https://www.gesetze-im-internet.de/ustg_1980/__13b.html) addresses recipient liability in Germany. [UStG § 14a](https://www.gesetze-im-internet.de/ustg_1980/__14a.html)(1) and (5) prescribe invoice indications in their respective cases. Scope covers the documented choice for December 2026.

## Current implementation

[invoice_build.go](../../../../../actions/invoice_build.go) · [gobl.go](../../../../../support/documents/gobl.go) · [de.go](../../../../../support/tax/countries/de/de.go) · [supply_notes.go](../../../../../support/documents/supply_notes.go) · [country.go](../../../../../support/tax/country/country.go) · [page.go](../../../../../support/documents/page.go) · [de.json](../../../../../lang/de.json)

## Formula and rounding

The issuer selects reverse charge. The document carries the reverse-charge tag and VAT key instead of an ordinary supplier rate or goods exemption. The German invoice note identifies the recipient as liable. The selection itself does not round amounts.

## Expected calculation and worked example

For a qualifying EUR 100 net service to an Austrian business, the supplier bills EUR 100 without adding German VAT. The German document displays “Steuerschuldnerschaft des Leistungsempfängers (Reverse Charge).”

## Edge cases

The setting cannot determine whether a service exception, fixed establishment, statutory threshold or special recipient condition applies. Destination tax and the buyer’s own tax return are outside the invoice calculation.

## Tests

[german_vat_test.go](../../../../../support/documents/german_vat_test.go) covers the GOBL reverse-charge key, zero supplier VAT, the net amount due and the German notice.
