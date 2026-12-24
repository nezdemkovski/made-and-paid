# TAX-30 · Reverse-charge sales

[Register](../../../README.md) · [Czechia / vat](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026 after the filing corrections · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Route the full issued base by partner region and supply code.

## Legal basis

**Scope** 2026, classified transactions for which the issuer has established the place of supply, recipient status and eligibility.

[Czech VAT Act 235/2004 Sb.](https://www.zakonyprolidi.cz/cs/2004-235) · [DPHDP3, lines 20, 21, 25, 26, 31](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3), §§ 9, 17, 64, 92a. [issuedReverseCharge](../../../../../support/tax/countries/cz/vat/return.go#L9) gives 25 for domestic RC, 20 for an intra-EU goods supply, 31 for the intermediary’s sale and 21 for ordinary B2B services under § 9(1). The stored party country and supply code cannot establish recipient registration, the place of supply or exemption status.

For goods dispatched from Czechia to a VAT-registered German purchaser satisfying [§ 64](https://www.zakonyprolidi.cz/cs/2004-235#p64), line 20 is required. Code 0 produces line 20. Without a recognized code the overview retains the document but assigns its base to no EU return line. The [eligibility check](../../../../../support/tax/countries/cz/vat/eligibility.go#L23) blocks the return and SH exports until the classification is known.

## Current implementation

[issuedReverseCharge](../../../../../support/tax/countries/cz/vat/return.go#L9), [issue severity](../../../../../support/tax/countries/cz/vat/issues.go#L17)

The [official instructions for lines 20–26 and 31](https://financnisprava.gov.cz/assets/tiskopisy/5412_22.pdf#page=2) reserve line 26 for other qualifying supplies with a deduction right. The foreign route here covers those supplies, including eligible services outside Czechia. Exports of goods with proof use line 22 under [TAX-29](TAX-29-ordinary-vat-sales.md). A foreign address alone cannot establish that line 26 applies. An explicit domestic reverse-charge selection can override a foreign address for a Czech registration. Northern Irish XI goods use the EU rules under [TAX-25](TAX-25-vat-partner-region.md).

## Formula and rounding

Use the full RC sale base. CZ → 25, outside EU → 26, EU codes 0/1 → 20, code 2 → 31, code 3 → 21.

## Expected calculation and worked example

An EU reverse-charge sale of goods coded 0 with base 3,500 adds 3,500 to line 20.

## Edge cases

Check that a missing code cannot turn goods into services.

## Tests

[Scenario review](../../../vat-audit.md#register-coverage) · 24 December 2026

[Explicit codes](../../../../../support/tax/countries/cz/vat/eu_lines_test.go#L100), [unclassified supply](../../../../../support/tax/countries/cz/vat/eligibility_test.go#L89) and [HTTP refusal of both XML exports](../../../../../tests/feature/vat_schemas_test.go#L19).

[Domestic override and supply counts](../../../../../tests/feature/vat_classification_test.go) · [Goods, transfers, triangulation and services](../../../../../support/tax/countries/cz/vat/eu_lines_test.go)
