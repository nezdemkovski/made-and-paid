# TAX-37 · EU recapitulative statement

[Register](../../../README.md) · [Czechia / vat](../../../tax.md)

**Verification status** Partial

**Last verified** 24 December 2026

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Group intra-EU supplies by customer and supply code before rounding.

## Legal basis

**Scope** 2026

[VAT Directive 2006/112/EC, Articles 262–264](https://eur-lex.europa.eu/legal-content/EN/TXT/PDF/?uri=CELEX%3A02006L0112-20250414#page=111) defines reportable supplies and periods. [Article 264(1)(d)–(f) and (2)](https://eur-lex.europa.eu/legal-content/EN/TXT/PDF/?uri=CELEX%3A02006L0112-20250414#page=112) requires totals per customer and Article 90 adjustments. For goods, report the adjustment in the period when the buyer was notified. [Article 265](https://eur-lex.europa.eu/legal-content/EN/TXT/PDF/?uri=CELEX%3A02006L0112-20250414#page=113) separately addresses triangular transactions. Article 266 permits additional national fields. [Regulation 904/2010, Article 21(2)(b)–(d)](https://eur-lex.europa.eu/eli/reg/2010/904/2024-01-01) governs access to VAT identification and aggregate values between authorities. Neither provision prescribes a Czech credit count or the treatment of a fully offset row.

[VAT Act § 102](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p102) and [DPHSHV Věta R](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHSHV) require grouping by registration and supply code. The amount includes signed corrections and rounds upward. The count describes supplies. [Section 31b](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p31b) allows multiple supplies on one document.

The [2026 form catalogue](https://financnisprava.gov.cz/cs/dane/danove-tiskopisy?rok=2026) lists 25 5525, model 7. Its [instructions on page 4](https://financnisprava.gov.cz/assets/tiskopisy/5525_7.pdf#page=4) require the number of supplies, subtract credits from the aggregate value and round the aggregate upward. A retained ordinary row must have a whole-crown amount. [Page 1](https://financnisprava.gov.cz/assets/tiskopisy/5525_7.pdf#page=1) distinguishes cancellation of a previously filed row in a subsequent statement from a current-period credit.

[Section 64(1)(c)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p64) makes reporting an actual qualifying goods supply relevant to exemption. [Sections 42(3) and 45(4)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p42) distinguish a correction from the document that can bundle several corrections. [Live EPO comparisons](../../../vat-audit.md#epo-test-mode) support keeping a positive count and an explicit value on a retained row. Neither the validator nor the historical example settles how many supplies one particular adjustment affected.

The [historical model 2 example on page 3](https://financnisprava.gov.cz/assets/cs/prilohy/ms-prime-dane/5525_2.pdf#page=3) counts the affected supplies positively for a credit, giving six for five deliveries and a credit affecting one. Model 7 omits that example and does not specify whether a fully offset group must be included. The historical convention explains the application’s default. The current EPO field rules for `pln_hodnota` require an integer on a retained row without `k_storno`. That condition alone cannot establish whether the row belongs in the statement. Confirm the affected count and zero-group treatment before filing.

[Financial Administration guidance on the UK transition and Northern Ireland](https://financnisprava.gov.cz/assets/cs/prilohy/d-seznam-dani/Info-dopady-BREXITu-na-DPH-od-20210101.pdf) keeps the UK within EU VAT treatment through 31 December 2020. From 2021 an XI registration can identify a Northern Irish movement of goods. It does not extend EU treatment to services.

The signed rounding example below tests the ceiling convention independently of the unresolved supply count and zero-group questions.

## Current implementation

[Group and round](../../../../../support/tax/countries/cz/vat/recapitulative.go#L30) · [Věta R](../../../../../support/tax/countries/cz/vat/epo_forms.go#L140) · [Filing restrictions](../../../../../support/tax/countries/cz/vat/eligibility.go#L23)

[Notification date migration](../../../../../database/migrations/2026_12_24_000022_record_vat_adjustment_notification.go) · [Adjustment input](../../../../../actions/invoice_build.go#L238) · [Period selection](../../../../../actions/vat_statements.go#L217) · [Period summary](../../../../../support/tax/countries/cz/cz.go#L111)

The [invoice form](../../../../../resources/js/features/invoices/components/invoice-form.tsx) submits the optional date through [invoice input](../../../../../actions/invoices.go) or [partial updates](../../../../../actions/document_changes.go). The [invoice model](../../../../../models/invoice.go) and [edit form](../../../../../actions/invoice_prefills.go) retain it. A copied invoice starts without notification evidence. The [filing input](../../../../../support/tax/country/country.go) carries separate return and statement document sets.

## Formula and rounding

For an Article 90 adjustment, record the date on which the buyer was notified in `vat_adjustment_notified_on`. Creation and edits reject dates outside the selectable filing years (1990–2100). This field applies to a correction of an intra-Community goods supply (code 0). The statement, including the check for earlier goods supplies in the year, uses that date. The VAT return and control statement retain their own dates. If the date is absent the statement provisionally uses the tax point, falling back to the issue date. Check this period against evidence of notification. The override does not apply to a correction of a previously misreported row, own transfers, triangular supplies or services.

Group qualifying EU reverse-charge transactions and classified intra-Community goods by country, VAT ID and code. Use only the zero-rate base for ordinary classified goods. Sum declared positive supply counts, defaulting to one per document when omitted. Reject a group above six digits. Round each signed base sum upward to whole CZK. A retained zero group explicitly reports zero value. A standalone credit of −200.50 declared against three supplies emits count 3, amount −200 and no cancellation marker.

For a GB partner from 2021 the filing classifier requires both an XI registration and a goods classification (intra-Community supply or reverse-charge codes 0, 1 or 2) for the EU route. A British service remains foreign. Confirm the movement of goods before entering the classification.

## Expected calculation and worked example

A single EUR-area customer receives four qualifying services invoiced together at CZK 800. The declaration uses code 3, count 4 and value 800. Five goods supplies for 4,000 and one credit for −200 notified in the same period give count 6 and value 3,800. If the goods were supplied in December and the buyer was notified in January, December shows 5 and 4,000. January shows 1 and −200.

The [statement preview](../../../../../resources/js/pages/VatStatements/Index.tsx) and [MCP summary](../../../../../actions/mcp_reports_tax.go) expose the exported row number, supply code, count and whole-crown value for groups with a credit, a zero value or missing notification evidence. The preview uses the same sorted groups as the XML and omits customer identifiers. A missing date on a goods correction or negative goods entry signals a provisional period. Confirm it against the notice before filing.

## Edge cases

The [DPHSHV Věta R specification](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHSHV) and [schema](../../../../../tests/feature/testdata/epo/dphshv.xsd#L445) allow two digits in the optional `c_rad`. Write 1 through 99, then omit that attribute while retaining every subsequent group in order. The review shows each group’s position in the exported sequence even when the XML omits its number.

A negative EU base triggers a [credit warning](../../../../../support/tax/countries/cz/vat/issues.go) in both the period review and MCP summary. The check uses the same signed base as the statement, including only the zero band for classified ordinary goods. A [mixed treatment](TAX-29-ordinary-vat-sales.md) blocks the statement instead of silently omitting potential goods supplies. An earlier mixed classification also prevents assuming quarterly eligibility for services.

These row checks follow the statement period. The source document warning follows the VAT return period.

Review omitted counts, advances, credit allocation and whether a fully offset group should remain. The count cannot be inferred from item quantity. Missing or unknown EU reverse-charge codes block return and SH exports. Missing buyer VAT ID blocks SH. [Period checks](TAX-24-monthly-and-quarterly-vat-periods.md) still apply.

The [archived DPHSHV schema](../../../../../tests/feature/testdata/epo/dphshv.xsd) explicitly lists XI. It describes the value as required on a non-cancellation row and credits as negative. It does not resolve whether to emit a fully offset group or how to count a stand-alone credit.

## Tests

[Groups 99, 100 and 101](../../../../../support/tax/countries/cz/vat/recapitulative_test.go#L92)

[Sorted review rows with positive, negative and zero totals](../../../../../support/tax/countries/cz/vat/recap_review_test.go) · [Review in the statement tab](../../../../../tests/e2e/tests/vat-statements.spec.ts)

[Invoice editor regression](../../../../../tests/e2e/tests/vat.spec.ts) · [Cross-year notification, unchanged VAT return and rejection of a notification on the original invoice](../../../../../tests/feature/vat_notification_test.go)

[Standalone credit with a declared affected count](../../../../../support/tax/countries/cz/vat/recapitulative_test.go#L83)

[Conflicting treatments and offsetting EU credits](../../../../../support/tax/countries/cz/vat/eligibility_test.go) · [Rejected exports](../../../../../tests/feature/vat_classification_test.go#L138)

[Northern Ireland regression](../../../../../support/tax/countries/cz/vat/zero_treatment_test.go)

[PostgreSQL and XML](../../../../../tests/feature/vat_classification_test.go#L72) · [Calculation test](../../../../../support/tax/countries/cz/vat/zero_treatment_test.go#L72) · [Filing audit](../../../vat-audit.md#register-coverage)
