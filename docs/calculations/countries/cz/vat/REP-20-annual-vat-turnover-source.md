# REP-20 · Annual VAT turnover source

[Register](../../../README.md) · [Czechia / vat](../../../cz.md)

**Verification status** Verified

**Last verified** 24 December 2026

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Collect local pre-tax amounts by taxable year for Czech registration monitoring. Keep a separate subtotal of documents the issuer has classified as eligible.

## Legal basis

**Scope** Calendar-year monitoring from 2025, eligibility examples for 2026.

[Czech VAT Act § 6](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p6) and [GFŘ registration guidance, section 1](https://financnisprava.gov.cz/assets/cs/prilohy/d-seznam-dani/11977_25_Informace_ke_zmenam_v_platcovstv2025.pdf#page=2) use calendar years. [§ 4a(1)–(3)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p4a) defines net domestic consideration, treats some deemed supplies as consideration and excludes transfers of long-term assets outside ordinary economic activity.

## Current implementation

[Adjustment availability](../../../../../actions/report_turnover.go) · [Report fields](../../../../../actions/reports.go) · [Report contract](../../../../../resources/js/types/reports.ts)

[turnoverQuery](../../../../../actions/report_turnover.go#L55) scopes rows to one company. [TurnoverInvoices](../../../../../support/reportquery/turnover.go#L10) keeps live, uncancelled invoices and corrections and takes the year from [documentDate](../../../../../support/reportquery/ledger.go#L46). [DashboardTurnoverOf](../../../../../actions/dashboard_panels.go#L28) uses the current year. [Invoice editing](../../../../../resources/js/features/invoices/components/invoice-form.tsx#L600) records the classification and optional eligible part in CZK. [New copies](../../../../../actions/invoice_prefills.go#L160) start unreviewed. [Server validation](../../../../../actions/invoice_build.go#L58) restricts the field to supported issuers and document types. · [2026_12_24_000004_classify_vat_turnover.go](../../../../../database/migrations/2026_12_24_000004_classify_vat_turnover.go)

The [annual adjustment](../../../../../actions/report_turnover.go) accepts a signed CZK amount and requires a reason for a nonzero entry for years from 2025. Saving replaces the same company and year. Zero clears the entry. [Storage](../../../../../database/migrations/2026_12_24_000019_vat_turnover_adjustments.go) · [Request](../../../../../handlers/vatthresholds/vatthresholds.go) · [Drilldown](../../../../../resources/js/pages/Reports/VatThreshold.tsx) · [Dashboard](../../../../../resources/js/features/vat-threshold/components/vat-turnover-widget.tsx)

Adjustment availability starts in 2025 and ends at the maximum report year. The annual view and drilldown consume the [same availability flag](WEB-29-turnover-threshold-controls.md).

## Formula and rounding

Sum signed local subtotals by taxable supply date, falling back to issue date. Group before rounding, then apply [REP-21](REP-21-turnover-after-reverse-charge.md). The all-invoices subtotal includes documents excluded from the VAT calculation. The separate signed adjustment applies once to confirmed turnover and leaves the invoice subtotal and counts unchanged. CZK 1,999,999.99 plus a documented CZK 0.02 gives CZK 2,000,000.01.

## Expected calculation and worked example

A consultancy invoices CZK 200,000 for the one-off disposal of a long-term company car outside ordinary activities. Selecting domestic exclusion gives CZK 200,000 in the source total and zero towards turnover. Until reviewed, an ordinary invoice of this amount still contributes CZK 200,000 to the estimate and zero to the confirmed subtotal.

## Edge cases

[Domestic portion validation](TAX-72-domestic-turnover-portion.md) covers the input boundaries.

Include the tax bases of qualifying deemed supplies under [§ 4a(2) and § 36(6)(a)–(b)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p36) through the annual adjustment. The filer must establish the correct year, valuation and completeness. The adjustment describes an annual balance and cannot determine the day a threshold was crossed. A December supply invoiced in January without a recorded supply date falls in January. Corrections use their own dates. Review their legal period and treatment separately. The calendar-year approach does not reconstruct the pre-2025 rolling period.

## Tests

[Classified transactions in PostgreSQL](../../../../../tests/feature/reports_test.go#L637) · [PATCH preservation, clearing and rejection](../../../../../tests/feature/api_invoices_test.go#L573) · [Year boundary and dashboard](../../../../../tests/feature/reports_test.go#L274)

[Adjustment, permissions and company isolation](../../../../../tests/feature/reports_test.go) · [Browser workflow](../../../../../tests/e2e/tests/reports.spec.ts)
