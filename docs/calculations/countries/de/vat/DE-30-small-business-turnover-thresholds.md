# DE-30 · Small business turnover thresholds

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Verified

**Last verified** 24 December 2026 for 2025 and 2026 threshold comparisons

**Code reviewed** 25 December 2026

## Purpose

Compare qualifying cash turnover with the German small business limits.

## Legal basis

[UStG § 19](https://www.gesetze-im-internet.de/ustg_1980/__19.html) and [BMF guidance, section 19.1](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Umsatzsteuer/Umsatzsteuer-Anwendungserlass/2025-03-18-sonderregelung-kleinunternehmer.pdf?__blob=publicationFile&v=3) cover the prior year, year of commencement and immediate loss of exemption on crossing.

## Current implementation

[Worksheet](../../../../../support/tax/countries/de/vatreport/report.go) · [Account and dates](../../../../../actions/german_vat.go) · [Annual progress](../../../../../actions/annual_turnover.go) · [Start year](../../../../../database/migrations/2026_12_24_000026_report_start_year.go)

[Settings](../../../../../actions/reports.go) · [Annual report](../../../../../handlers/reports/reports.go) · [Dashboard](../../../../../handlers/dashboardprops/dashboardprops.go) · [Progress display](../../../../../resources/js/features/vat-threshold/components/annual-progress.tsx) · [Year entry](../../../../../resources/js/pages/Reports/Settings.tsx)

## Formula and rounding

Use EUR 25,000 in the start year and EUR 100,000 otherwise. Prior-year turnover above EUR 25,000 rules out the exemption. Compare the signed cumulative total to the limit before rounding progress. Keep the first crossing ID. The 90% warning is a product choice. The gauge caps at 100%, with two decimal places. Only German non-payers receive progress.

## Expected calculation and worked example

EUR 90,000 triggers a warning in an established business. EUR 100,000 remains at the threshold. Another cent crosses it and the entire crossing transaction requires review. A new business reaches its threshold at EUR 25,000.

## Edge cases

The gauge marks an excess only when the current total is strictly above its limit. A business with EUR 25,001 in the previous year and no current receipts sees the prior-year warning and a 0% gauge. After a refund brings EUR 100,001 down to EUR 80,001, the first crossing stays visible while the gauge returns below 100%.

The owner supplies the actual start year. An unknown start year uses the established-business scenario. Review any earlier or external business activity and waivers. A refund after a crossing leaves the crossing visible. Check [receipt classification](DE-31-qualifying-receipts.md) separately.

## Tests

[Current gauge and prior-year warning](../../../../../tests/e2e/tests/accounting.spec.ts) · [PostgreSQL examples](../../../../../tests/feature/german_vat_report_test.go) · [Thresholds, timing and corrections](../../../../../support/tax/countries/de/vatreport/report_test.go)
