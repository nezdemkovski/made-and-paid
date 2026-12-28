# DE-35 · Recapitulative statement

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Partial

**Last verified** 28 December 2026 for 2026 and 2027 ordinary EU goods and services

**Code reviewed** 28 December 2026

## Purpose

Prepare a ZM breakdown by VAT ID and transaction kind.

## Legal basis

[UStG § 18a](https://www.gesetze-im-internet.de/ustg_1980/__18a.html), [§ 18b](https://www.gesetze-im-internet.de/ustg_1980/__18b.html) and [ELSTER ZM instructions](https://download.elster.de/bop/importsheet/Benutzeranleitung_ZM_Import.pdf) describe timing, grouping and entry. The [Jahressteuergesetz 2026](https://www.recht.bund.de/eli/bund/bgbl-1/2026/408) leaves §§ 18a and 18b unchanged in 2027. Its § 18a change for consignment stock applies from 1 July 2029. The [BZSt](https://www.bzst.de/DE/Unternehmen/Umsatzsteuer/ZusammenfassendeMeldung/zusammenfassendemeldung_node.html) keeps the 25-day deadline.

## Current implementation

[Worksheet](../../../../../support/tax/countries/de/vatreport/report.go) · [Supported years](../../../../../support/tax/countries/de/vatreport/years.go) · [Account and dates](../../../../../actions/german_vat.go) · [Sales and advances](../../../../../support/tax/countries/de/vatreport/sales.go) · [Identifier checks](../../../../../support/tax/countries/de/cross_border.go)

## Formula and rounding

Check both VAT IDs. For goods use the invoice date no earlier than delivery and no later than the end of the following month. For qualifying EU services use supply date. Use the full qualifying base on the final invoice before subtracting advances. Exclude proformas and advance tax documents from ZM. This applies to both partial and complete prepayments. Group by recipient VAT ID and L for goods or S for services. Sum signed EUR bases before dropping fractional euros towards zero. For mixed EUR invoices split the zero-rate bands by source line once. Exclude exports and inbound purchases.

## Expected calculation and worked example

Two EUR 101.55 deliveries to one Austrian VAT ID give one L row for EUR 203. A EUR 120 service to the same buyer, prepaid in full in November and supplied in December, gives a separate December S row for EUR 120 and the same base in UStVA box 21. A EUR 12 third-country export appears only in UStVA box 43.

## Edge cases

Determine ZM frequency independently of UStVA. Review fractional-euro treatment, earlier-period amendments, triangulation, transfers, consignment stock and foreign-currency invoices with mixed exemptions. Verify ID validity, transport and recipient liability externally. Review unidentified rows before entry.

## Tests

[PostgreSQL examples](../../../../../tests/feature/german_vat_report_test.go) · [Thresholds, timing and corrections](../../../../../support/tax/countries/de/vatreport/report_test.go)
