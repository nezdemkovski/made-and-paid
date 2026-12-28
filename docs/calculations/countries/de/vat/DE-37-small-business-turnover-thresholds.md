# DE-37 · Small business turnover thresholds

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Verified

**Last verified** 28 December 2026 for 2025, 2026 and 2027 threshold comparisons

**Code reviewed** 28 December 2026

## Purpose

Compare qualifying cash turnover with the German small business limits.

## Legal basis

[UStG § 19](https://www.gesetze-im-internet.de/ustg_1980/__19.html) and [BMF guidance, section 19.1](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Umsatzsteuer/Umsatzsteuer-Anwendungserlass/2025-03-18-sonderregelung-kleinunternehmer.pdf?__blob=publicationFile&v=3) cover the prior year, year of commencement and immediate loss of exemption on crossing. The [Jahressteuergesetz 2026](https://www.recht.bund.de/eli/bund/bgbl-1/2026/408) changes § 19a but not § 19 from 1 January 2027. [ELSTER’s UStVA 2027 instructions](https://www.elster.de/eportal/helpGlobal?themaGlobal=help_ustva_2027) repeat EUR 25,000 for the prior year and the start year and EUR 100,000 for the current year.

## Current implementation

[Worksheet](../../../../../support/tax/countries/de/vatreport/report.go) · [Limits by year](../../../../../support/tax/countries/de/vatreport/years.go) · [Account and dates](../../../../../actions/german_vat.go) · [Annual progress](../../../../../actions/annual_turnover.go) · [Start year](../../../../../database/migrations/2026_12_24_000026_report_start_year.go)

[Settings](../../../../../actions/reports.go) · [Annual report](../../../../../handlers/reports/reports.go) · [Dashboard](../../../../../handlers/dashboardprops/dashboardprops.go) · [Progress display](../../../../../resources/js/features/vat-threshold/components/annual-progress.tsx) · [Year entry](../../../../../resources/js/pages/Reports/Settings.tsx)

## Formula and rounding

Take the limits from the checked year. Use EUR 25,000 in the start year and EUR 100,000 otherwise. Prior-year turnover above EUR 25,000 rules out the exemption. The limits are the same in 2025, 2026 and 2027. A year without checked limits shows no progress. Compare the signed cumulative total to the limit before rounding progress. Group receipts by payment date. The opening balance plus all positive receipts gives the highest possible turnover that day. A closing balance above the limit confirms a crossing. If only the highest possible turnover exceeds the limit, ask the owner to check the payment order. Keep a confirmed crossing visible after later refunds. The 90% warning is a product choice. The gauge caps at 100%, with two decimal places. Only German non-payers receive progress.

## Expected calculation and worked example

EUR 90,000 triggers a warning in an established business. EUR 100,000 remains at the threshold. Another cent crosses it and the entire crossing transaction requires review. A new business reaches its threshold at EUR 25,000.

Two first-year receipts of EUR 15,000 on the same day bring turnover to EUR 30,000. The business exceeds the limit. If the receipts belong to different invoices, the payment date alone cannot identify which invoice crossed it.

A new business starts the day at EUR 2,000. A EUR 24,000 payment and a EUR 2,000 refund leave EUR 24,000. Turnover could have reached EUR 26,000 if the payment came first. Another EUR 2,000 the next day confirms a crossing, but the first crossing date is still uncertain.

## Edge cases

Dashboard and Reports link an invoice only when the start year is known and all qualifying receipts on the first crossing date belong to one invoice. An earlier possible crossing also prevents attribution. Invoice IDs cannot establish payment order. The calculator returns `crossing_id` zero for an ambiguous date and never substitutes a later invoice. It also omits the link when prior-year turnover already ruled out the exemption. These link rules are product choices.

The gauge marks an excess only when the current total is strictly above its limit. A business with EUR 25,001 in the previous year and no current receipts sees the prior-year warning and a 0% gauge. After a refund brings EUR 100,001 down to EUR 80,001, the first crossing stays visible while the gauge returns below 100%.

The owner supplies the actual start year. An unknown start year uses the established-business scenario. Review any earlier or external business activity and waivers. A refund after a crossing leaves the crossing visible. Check [receipt classification](DE-38-qualifying-receipts.md) separately.

## Tests

[Current gauge and prior-year warning](../../../../../tests/e2e/tests/accounting.spec.ts) · [PostgreSQL examples](../../../../../tests/feature/german_vat_report_test.go) · [Year change](../../../../../tests/feature/german_year_change_test.go) · [Thresholds, timing and corrections](../../../../../support/tax/countries/de/vatreport/report_test.go)
