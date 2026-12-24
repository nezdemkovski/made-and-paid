# TAX-25 · VAT partner region

[Register](../../../README.md) · [Czechia / vat](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Classify a trading partner for domestic, EU or foreign filing branches.

## Legal basis

**Scope** 2026

[VAT Act §§ 7–10](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p7), in particular [§ 10](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p10), locate sufficiently property-related services at the property. Domestic reverse charge separately requires the conditions in [§§ 92a and 92e](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p92a). A Czech place of supply alone does not establish reverse charge.

[Financial Administration guidance on the UK transition and Northern Ireland](https://financnisprava.gov.cz/assets/cs/prilohy/d-seznam-dani/Info-dopady-BREXITu-na-DPH-od-20210101.pdf) keeps the UK within EU VAT treatment through 31 December 2020. From 2021 an XI registration can identify a Northern Irish movement of goods. It does not extend EU treatment to services.

## Current implementation

[Region and overrides](../../../../../support/tax/countries/cz/vat/documents.go#L103) · [Invoice validation](../../../../../actions/invoice_build.go#L118) · [Received services](../../../../../support/tax/countries/cz/vat/return.go#L20)

## Formula and rounding

For issued reverse charge, an explicit domestic classification with a Czech VAT ID takes precedence over the buyer’s address. Otherwise blank country or CZ selects domestic, EU membership at the tax point selects EU and the remaining countries select foreign. For a received special service the actual supplier remains foreign for A.2 while the return uses lines 12–13.

For a GB partner from 2021 the filing classifier requires both an XI registration and a goods classification (intra-Community supply or reverse-charge codes 0, 1 or 2) for the EU route. A British service remains foreign. Confirm the movement of goods before entering the classification.

## Expected calculation and worked example

A German-based buyer registered in Czechia receives eligible Czech construction services for CZK 1,200. With domestic reverse charge explicitly selected, line 25 and A.1 receive 1,200 and the EU statement receives zero.

Goods worth 500 shipped to a qualifying XI buyer go to line 20 and the XI statement row. The same buyer’s general-rule service for 500 goes to line 26. Goods acquired from XI for 1,000 at 21% produce line 3 tax of 210.

## Edge cases

The issuer must verify the statutory conditions, establishment involved, registration and actual place. Unclassified documents still rely on the partner region. Do not select domestic reverse charge for an ordinary Czech-taxed service.

## Tests

[Northern Ireland regression](../../../../../support/tax/countries/cz/vat/zero_treatment_test.go)

[PostgreSQL and XML](../../../../../tests/feature/vat_classification_test.go#L72) · [Calculation test](../../../../../support/tax/countries/cz/vat/zero_treatment_test.go#L49) · [Filing audit](../../../vat-audit.md#register-coverage)
