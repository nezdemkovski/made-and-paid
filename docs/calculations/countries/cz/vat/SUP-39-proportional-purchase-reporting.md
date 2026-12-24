# SUP-39 · Proportional purchase reporting

[Register](../../../README.md) · [Czechia / vat](../../../support.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 after the filing corrections · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Mark partial deductions and exclude zero-value deductible bands.

## Legal basis

**Review on 23 December 2026** · Czech rules in force in December 2026.

[DPHKH1 B.2, pomer](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHKH1) marks [§ 75 proportional use](https://www.zakonyprolidi.cz/cs/2004-235#p75). A [§ 76 coefficient](https://www.zakonyprolidi.cz/cs/2004-235#p76) for exempt activity is a separate calculation. The [Financial Administration instructions, B.2](https://financnisprava.gov.cz/assets/cs/prilohy/d-placeni-dani/Pokyny_k_vyplneni_elektronickeho_formulare_kontrolniho_hlase.pdf#page=8) test the full gross amount before reporting the proportional base and tax. This agrees for ordinary purchases.

**Selected passenger car.** For a qualifying passenger car acquired as a fixed asset in 2026, [VAT Act § 72(3)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p72) caps input VAT at 420,000 before proportional use. [GFŘ section 8, example 2](https://financnisprava.gov.cz/assets/cs/prilohy/d-seznam-dani/2032-24-Informace-GFR-k-uplatnovani-DPH-u-vybraneho-osobniho.pdf#page=5) explicitly requires B.2 base 1,200,000 and VAT 168,000 on a 3,000,000 base, VAT 630,000 and 40% use. When marked for the statutory cap and placed into use in the same period, the acquisition now produces both amounts on lines 40 and 47 and in B.2 with pomer=A. An unmarked ordinary purchase still gives 252,000 VAT at that share.

[§ 101c](https://www.zakonyprolidi.cz/cs/2004-235#p101c) addresses VAT payers. The [document query and decoder](../../../../../actions/vat_statements.go#L216) exclude ordinary nonpayer purchases and set a zero share on retained purchases with a nonpayer snapshot. The exporter blocks KH for identified persons.

## Current implementation

[control_statement.go](../../../../../support/tax/countries/cz/vat/control_statement.go#L100), [deductibleBands](../../../../../support/tax/countries/cz/vat/bands.go#L85), [pomer and section C](../../../../../support/tax/countries/cz/vat/epo_forms.go#L115), [nonpayer share](../../../../../actions/vat_statements.go#L288)

## Formula and rounding

Flag B2 as proportional only for an explicit deduction percentage below 100. Exclude ordinary received rows if all deductible bands become zero. Control section C uses the return with default options even for an identified person and copies unrounded fields before [TAX-56](TAX-56-epo-monetary-field-formatting.md). For a flagged standard-rate car, first limit input tax to 420,000 and retain the whole base. Then apply the § 75 business share to both values. Line 47 repeats the acquisition amounts without adding a second deduction. Ordinary inputs bypass the cap. This rule assumes one qualifying car per marked document and excludes later technical improvements, cumulative advances and the § 76 calculation in [TAX-32](TAX-32-input-vat-return-lines.md). Section C copies the ordinary purchase base but does not independently validate the B.2 VAT amount.

## Expected calculation and worked example

A qualifying domestic purchase of 12,100 gross with 50% deduction gives 5,000 base and 1,050 VAT at 21%, marked proportional in B2.

## Edge cases

Check that a 0% deduction leaves no ordinary purchase row.

## Tests

[Scenario review](../../../vat-audit.md#register-coverage) · 24 December 2026

[Proportional flags](../../../../../support/tax/countries/cz/vat/control_statement_test.go#L65), [ordinary versus capped purchase](../../../../../support/tax/countries/cz/vat/proportional_test.go#L90) and [self-assessed acquisition with full output VAT](../../../../../support/tax/countries/cz/vat/proportional_test.go#L117).

[Purchase eligibility](../../../../../support/tax/countries/cz/vat/documents.go#L148) accepts ordinary domestic purchases or self-assessed intra-EU goods and transfers with supplier VAT identification. See the [expense-to-XML test](../../../../../tests/feature/car_deduction_test.go#L36).
