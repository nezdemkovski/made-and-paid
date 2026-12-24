# TAX-24 · Monthly and quarterly VAT periods

[Register](../../../README.md) · [Czechia / vat](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026 after the filing corrections · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Summarize eligible and omitted documents separately for every filing period.

## Legal basis

**Scope** 2026

[Czech VAT Act 235/2004 Sb.](https://www.zakonyprolidi.cz/cs/2004-235) · [§§ 99–99a](https://www.zakonyprolidi.cz/cs/2004-235#p99), [§ 101e](https://www.zakonyprolidi.cz/cs/2004-235#p101e), [§ 102](https://www.zakonyprolidi.cz/cs/2004-235#p102). [VatYearOf](../../../../../actions/vat_statements.go#L368) builds all calendar months and quarters. A quarterly VAT return requires eligibility. A legal entity files its control statement monthly even with quarterly returns. [Export](../../../../../actions/vat_statements.go#L519) evaluates the requested period with the filer profile and document history.

[Filing restrictions](../../../../../support/tax/countries/cz/vat/eligibility.go#L23) prevent quarterly KH for a legal person and all KH for an identified person. Identified persons use monthly returns and SH. Goods, own transfers or middle-person sales require monthly SH for the quarter and the rest of the year. Earlier unclassified EU sales also block quarterly SH as a precaution. Quarterly XML requires a declaration that the company chose and qualifies for that period under [§ 99a](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p99a). Previous-year domestic turnover must be at most CZK 15 million. Check group membership, unreliable-payer status, the registration year and following year, any approved exception and the January notice or continuing quarterly election. A change to unreliable status affects the next quarter. These facts come from the filer. The confirmation cannot override a monthly-only restriction under [§§ 101e and 102](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p102).

## Current implementation

[VatYearOf](../../../../../actions/vat_statements.go#L368), [filing adapter](../../../../../support/tax/countries/cz/cz.go#L142), [periodAttrs](../../../../../support/tax/countries/cz/vat/epo_xml.go#L88) · [eligibility.go](../../../../../support/tax/countries/cz/vat/eligibility.go)

[Period confirmation](../../../../../resources/js/pages/VatStatements/Index.tsx) is scoped to the current year, period and form. The [download request](../../../../../handlers/vatfilings/vatfilings.go) passes the confirmation to [VatFileOf](../../../../../actions/vat_statements.go). Quarterly XML without confirmation returns HTTP 422. Period summaries and workbooks remain available for comparison.

## Formula and rounding

Evaluate 12 months and four quarters with both boundary dates included. Recompute each quarter from documents. Count included and excluded documents separately. For quarterly SH, read earlier documents from 1 January for eligibility only. Use the same [goods adjustment notification period](TAX-37-eu-recapitulative-statement.md) for the earlier history and the current quarter.

## Expected calculation and worked example

One eligible document on 1 January and one on 31 March give two documents in Q1. A third on 1 April belongs to Q2.

## Edge cases

Check a quarter whose rounded total differs from the sum of rounded months.

## Tests

[Scenario review](../../../vat-audit.md#register-coverage) · 24 December 2026

[Calendar boundaries](../../../../../tests/feature/vat_statements_test.go#L194), [prior goods in the same year](../../../../../tests/feature/vat_statements_test.go#L474), [identified person](../../../../../support/tax/countries/cz/vat/eligibility_test.go#L106) and [legal-person KH](../../../../../support/tax/countries/cz/vat/eligibility_test.go#L127). The [browser test](../../../../../tests/e2e/tests/vat-statements.spec.ts#L197) verifies that a monthly-only form has no quarterly download link.

[Allowed services, missing confirmation and earlier goods](../../../../../tests/feature/vat_statements_test.go) · [Filing schema combinations](../../../../../tests/feature/vat_schemas_test.go)
