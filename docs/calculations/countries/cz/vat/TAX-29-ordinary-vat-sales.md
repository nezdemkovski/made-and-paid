# TAX-29 · Ordinary VAT sales

[Register](../../../README.md) · [Czechia / vat](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Allocate sales outside reverse charge to the VAT return.

## Legal basis

**Scope** 2026, ordinary taxable sales and explicitly classified zero-rate supplies as described below.

[DPHDP3 lines 1, 2, 20, 22, 26 and 50](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3) separate taxable supplies, [intra-Community goods under § 64](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p64), [exports under § 66](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p66) and [exemptions without deduction under § 51](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p51). A zero percentage alone cannot establish which exemption applies.

[Financial Administration guidance on the UK transition and Northern Ireland](https://financnisprava.gov.cz/assets/cs/prilohy/d-seznam-dani/Info-dopady-BREXITu-na-DPH-od-20210101.pdf) keeps the UK within EU VAT treatment through 31 December 2020. From 2021 an XI registration can identify a Northern Irish movement of goods. It does not extend EU treatment to services.

## Current implementation

[Classification](../../../../../support/tax/countries/cz/vat/documents.go#L81) · [Return](../../../../../support/tax/countries/cz/vat/return.go#L39) · [Stored lines](../../../../../actions/vat_statements.go#L212)

## Formula and rounding

Ordinary standard and reduced bands enter lines 1 and 2. A single treatment shared by zero-rate lines routes just their signed local base. Export with a non-EU buyer uses line 22, intra-Community goods with an EU buyer and VAT number use 20 and SH code 0, and explicit exemption without deduction uses 50. Round once per return line.

For a GB partner from 2021 the filing classifier requires both an XI registration and a goods classification (intra-Community supply or reverse-charge codes 0, 1 or 2) for the EU route. A British service remains foreign. Confirm the movement of goods before entering the classification.

## Expected calculation and worked example

A qualifying CZK 5,000 export to a US buyer produces pln_vyvoz=5000. An unrelated CZK 200 taxable row remains on line 1 with 42 VAT. EU goods of 1,500.40 round to 1,500 on the return and upward to 1,501 on SH.

## Edge cases

An unclassified zero-rate group retains a warning. An unclassified foreign group defaults to line 26, while an unclassified domestic group has no zero-rate return entry. Different zero treatments on the same document, atypical destinations, proof of dispatch and VAT ID validity require review.

For a CZK invoice without advances the [filing query](../../../../../actions/vat_statements.go) pairs zero-rate lines with the corresponding GOBL bases by position. [AllocateZeroLines](../../../../../support/tax/countries/cz/vat/documents.go) separates exemptions without deduction from either exports or intra-Community goods. Their signed sum must equal the recorded zero-rate base, even if the two parts cancel. The [EU statement](../../../../../support/tax/countries/cz/vat/recapitulative.go) takes only the intra-Community amount. A German buyer with CZK 1,500 in qualifying goods, 500 exempt and 100 at 21% gives line 20 and SH 1,500, line 50 of 500, and line 1 of 100 plus 21 VAT.

Missing classifications within a mixed group, unsupported currencies, applied advances or unreconciled amounts block [both XML exports](../../../../../support/tax/countries/cz/vat/eligibility.go), the workbook and [MCP summary](../../../../../actions/mcp_reports_tax.go). The [filing page](../../../../../resources/js/pages/VatStatements/Index.tsx) identifies these cases. The control statement remains independent. Verification covers explicitly classified supplies. The filer must establish the destination, exemption and supporting evidence.

## Tests

[Conflicting treatments and offsetting EU credits](../../../../../support/tax/countries/cz/vat/eligibility_test.go) · [Reconciled XML, XSD and rejected exports](../../../../../tests/feature/vat_classification_test.go#L138)

[Northern Ireland regression](../../../../../support/tax/countries/cz/vat/zero_treatment_test.go)

[PostgreSQL and XML](../../../../../tests/feature/vat_classification_test.go#L41) · [Calculation test](../../../../../support/tax/countries/cz/vat/zero_treatment_test.go#L10) · [Filing audit](../../../vat-audit.md#register-coverage)

[Net-zero mixed invoice and invalid allocations](../../../../../support/tax/countries/cz/vat/zero_treatment_test.go)
