# SUP-40 · EPO return presence flags

[Register](../../../README.md) · [Czechia / vat](../../../support.md)

**Verification status** Partial

**Last verified** 24 December 2026

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Set the technical section C flag from rounded fields independently of the net VAT balance. Warn when the period contains records but no amounts survive rounding.

## Legal basis

**Scope** 2026

[DPHDP3, Věta D, `trans`](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3) specifies A when a tax obligation arose and N otherwise. [Form 25 5412, page 1](https://financnisprava.gov.cz/assets/tiskopisy/5412_22.pdf#page=1) reserves the cross for a return with no section C data. These tests are distinct from the obligation to file. Under [VAT Act § 101(3)–(5)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p101), a domestic payer generally files even without a liability to declare. Separate rules apply to non-established payers and identified persons.

[Tax Code § 3](https://www.zakonyprolidi.cz/cs/2009-280/zneni-20260101#p3) ties the tax obligation to the underlying facts. [VAT Act § 20a(1)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p20a) makes the taxable supply the ordinary declaration trigger. A qualifying correction is a separate taxable supply reported for its applicable period under [§ 42(3), (6)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p42). A same-period credit can therefore cancel the amount while both events remain reportable.

[VAT Act § 51(2)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p51-2) requires the declaration of exempt supplies without deduction and applies § 42 to corrections by analogy. [Tax Code § 2(4)](https://www.zakonyprolidi.cz/cs/2009-280/zneni-20260101#p2-4) includes deductions in the definition of tax. [VAT Act § 72(5)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p72-5) ties the entitlement to deduct to the underlying taxable event. The flag uses amounts actually claimed.

[VAT Directive 2006/112/EC, Article 250(1), reproduced in CJEU C‑332/15, paragraph 9](https://eur-lex.europa.eu/legal-content/EN/TXT/PDF/?uri=CELEX%3A62015CJ0332#page=4) covers information needed to calculate tax and deductions, including relevant exempt transactions. It leaves the Czech XML flag unspecified. For instance, [§ 51](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p51) and [§ 56a](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p56a) can exempt residential rent while its value still belongs on line 50.

## Current implementation

[Return aggregation](../../../../../support/tax/countries/cz/vat/return.go) · [EPO export](../../../../../support/tax/countries/cz/vat/epo.go) · [XML presence](../../../../../support/tax/countries/cz/vat/epo_forms.go#L55) · [Zero-rate treatment](../../../../../support/tax/countries/cz/vat/documents.go#L81)

[The summary](../../../../../support/tax/countries/cz/vat/return_totals.go) tracks rounded section C data separately. [Period review](../../../../../actions/vat_statements.go) warns about documents or traveller refunds with no rounded entries. [The filing page](../../../../../resources/js/pages/VatStatements/Index.tsx) prompts the filer to check omissions, offsets and rounding.

## Formula and rounding

Use `trans=A` when a monetary line survives period aggregation and rounding or the provisional coefficient on line 52 is nonzero. Use `trans=N` otherwise. Keep an explicit zero coefficient in the XML. The annual coefficient on line 53 alone does not set the flag. Keep the actual settlement change and asset adjustment even if no other entry survives. Emit Věta 3 for nonzero triangular lines and Věta 5 for line 50 or coefficient data.

## Expected calculation and worked example

A CZK 0.40 sale with CZK 0.08 VAT, a deduction of those amounts alone and a sale of 23 plus its full same-period credit all produce empty rounded sections and `trans=N`. A CZK 15,000 exempt lease produces `trans=A` and `plnosv_kf="15000"`. Nonzero sales and deductions that merely offset in the final balance still produce A.

## Edge cases

[Live EPO comparisons](../../../vat-audit.md#epo-test-mode) resolved the empty-section boundary. A nonzero change on line 53 or 60 alone is different. The application preserves A because section C contains a monetary adjustment. EPO returned a type N diagnostic for A and no flag diagnostic for N in these cases. The filing page asks for review. Confirmation is needed before declaring that a return with a monetary adjustment has no section C data. This is the remaining reason for Partial.

## Tests

[Zero totals, explicit zero coefficient and empty return](../../../../../support/tax/countries/cz/vat/epo_forms_test.go) · [Rounded summary](../../../../../support/tax/countries/cz/vat/return_totals_test.go) · [PostgreSQL and XML](../../../../../tests/feature/vat_statements_test.go) · [Foreign VAT exclusion](../../../../../tests/feature/vat_filing_issues_test.go) · [Browser periods](../../../../../tests/e2e/tests/vat-statements.spec.ts)

[VAT classification](../../../../../tests/feature/vat_classification_test.go#L41) · [Zero treatment](../../../../../support/tax/countries/cz/vat/zero_treatment_test.go#L10) · [Filing audit](../../../vat-audit.md#register-coverage)
