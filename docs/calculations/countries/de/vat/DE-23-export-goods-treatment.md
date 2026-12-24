# DE-23 · Export goods treatment

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Partial

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026

## Purpose

Separate confirmed goods exports from other zero-rate sales to customers outside the EU.

## Legal basis

[UStG § 4](https://www.gesetze-im-internet.de/ustg_1980/__4.html) no. 1(a), [UStG § 6](https://www.gesetze-im-internet.de/ustg_1980/__6.html) and [UStG § 14](https://www.gesetze-im-internet.de/ustg_1980/__14.html)(4) no. 8 cover the exemption, export conditions and the invoice indication. Scope covers ordinary goods exported from Germany in December 2026.

## Current implementation

[invoice_build.go](../../../../../actions/invoice_build.go) · [gobl.go](../../../../../support/documents/gobl.go) · [de.go](../../../../../support/tax/countries/de/de.go) · [supply_notes.go](../../../../../support/documents/supply_notes.go) · [country.go](../../../../../support/tax/country/country.go) · [page.go](../../../../../support/documents/page.go) · [de.json](../../../../../lang/de.json)

## Formula and rounding

The invoice builder uses the customer country and EU membership on the supply date or issue date as a candidate. The export key and VATEX-EU-G require explicit export treatment on a matching zero-rate line. The seller must charge VAT in the ordinary regime and reverse charge must be off. The rendered invoice identifies the export exemption. This classification has no rounding step.

## Expected calculation and worked example

A US customer purchases EUR 100 of goods. Without a declaration the address alone produces no export key. With an eligible shipment and declared export treatment, the invoice shows the export exemption.

## Edge cases

Evidence of dispatch and customs clearance lies outside the calculation. A billing address cannot prove shipment, and Northern Ireland goods require separate review. The classification does not establish a service’s place of supply.

## Tests

[german_vat_test.go](../../../../../support/documents/german_vat_test.go) covers US addresses with and without export treatment, incompatible intra-Community treatment and the printed export note.
