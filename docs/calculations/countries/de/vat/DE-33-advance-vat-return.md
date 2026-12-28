# DE-33 · Advance VAT return

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Partial

**Last verified** 28 December 2026 for the selected 2026 and 2027 USt 1 A boxes

**Code reviewed** 28 December 2026

## Purpose

Prepare German UStVA figures for manual review and entry.

## Legal basis

[BMF 2026 USt 1 A and instructions](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Umsatzsteuer/2025-12-29-vordruckmuster-USt-voranmeldung-2026.pdf?__blob=publicationFile&v=2) define the box numbers and full-euro bases. For 2027, [ELSTER’s UStVA 2027 instructions](https://www.elster.de/eportal/helpGlobal?themaGlobal=help_ustva_2027) keep every box used here with the same heading and still ask for bases in full euros. The [BMF letter of 22 December 2026](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Umsatzsteuer/2026-12-22-vordruckmuster-USt-voranmeldung-2027.html) publishes the 2027 form. Its site refused automated requests on 28 December 2026, so the comparison used ELSTER. [UStG § 18](https://www.gesetze-im-internet.de/ustg_1980/__18.html) governs reporting periods. [UStG § 12](https://www.gesetze-im-internet.de/ustg_1980/__12.html) keeps 19% and 7% in 2027. The [Jahressteuergesetz 2026](https://www.recht.bund.de/eli/bund/bgbl-1/2026/408) changes neither the rates nor §§ 16, 18, 18b and 20 from 1 January 2027.

## Current implementation

[Worksheet](../../../../../support/tax/countries/de/vatreport/report.go) · [Supported years](../../../../../support/tax/countries/de/vatreport/years.go) · [Account and dates](../../../../../actions/german_vat.go) · [Sales and advances](../../../../../support/tax/countries/de/vatreport/sales.go) · [Period and download](../../../../../handlers/accountingreports/accountingreports.go) · [Report](../../../../../resources/js/pages/Reports/Accounting.tsx)

[Purchase tax allocation](../../../../../support/tax/countries/de/vatreport/purchases.go)

## Formula and rounding

Group EUR bases before dropping fractional euros towards zero. Apply 19% to boxes 81 and 89 and 7% to 86 and 93. For box 46 use the corresponding self-assessed tax in box 47. Report qualifying EU goods in 41, exports in 43, domestic recipient-liability sales in 60, EU B2B services in 21 and other foreign services in 45. Subtract deductible amounts from 66, 61 and 67. Preserve cents for tax. Box 21 uses the full qualifying service base at supply, including previously collected amounts, under [§ 18b UStG](https://www.gesetze-im-internet.de/ustg_1980/__18b.html). Box 67 takes the difference between successive cumulative rounded deductions for that purchase. See [recognition dates](DE-39-vat-recognition-dates.md) for foreign receipts and [EU purchases](DE-34-input-vat-and-eu-purchases.md) for service advances. The limited small business worksheet includes self-assessed purchases without input deduction and excludes sales. The source list retains the underlying tax amounts, document links and one-based source line numbers. Multiple matching positions describe a single GOBL band, with one combined amount.

## Expected calculation and worked example

Two ordinary 19% sales of EUR 100.55 net give a combined EUR 201.10. Box 81 takes EUR 201, yielding EUR 38.19. With EUR 9.50 deductible tax the draft balance is EUR 28.69.

## Edge cases

Resolve missing payment-month rates and flagged corrections before relying on totals. Select one calendar month or a quarter starting January, April, July or October in a year with a checked form, currently 2026 and 2027. The page opens on the current month. On 1 January 2027 that is January 2027. December 2026 stays selectable. An unchecked year, such as 2028, is refused until its form has been compared. Check filing frequency independently. A blank worksheet cannot rule out an obligation. Review unidentified zero rates, foreign place of supply and every flagged item. Additional boxes, special schemes, prepayment offsets, corrections to earlier returns and ELSTER transmission require separate handling. The downloaded JSON is a worksheet.

## Tests

[PostgreSQL examples](../../../../../tests/feature/german_vat_report_test.go) · [Year change](../../../../../tests/feature/german_year_change_test.go) · [Thresholds, timing and corrections](../../../../../support/tax/countries/de/vatreport/report_test.go)
