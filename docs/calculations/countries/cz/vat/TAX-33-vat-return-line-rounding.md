# TAX-33 · VAT return line rounding

[Register](../../../README.md) · [Czechia / vat](../../../tax.md)

**Verification status** Partial

**Last verified** 24 December 2026 for field precision only

**Code reviewed** 24 December 2026 after the filing corrections · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Round each accumulated line before calculating the return summary.

## Legal basis

**Scope** 2026

[Form 25 5401, model 26, page 1](https://financnisprava.gov.cz/assets/tiskopisy/5401_26.pdf#page=1) requires whole crowns. In [live EPO test mode](../../../vat-audit.md#epo-test-mode) both integer candidates passed, while the fractional input failed the structure check. The validator sees no source documents from which to reconstruct the tie.

The Czech Financial Administration’s [DPHDP3 specification](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3) gives section I, line 1 taxable base (`obrat23`) fourteen digits and zero decimal places. Both −20 and −21 fit that format. The [return instructions, form 25 5412, model 22](https://financnisprava.gov.cz/assets/tiskopisy/5412_22.pdf) provide no worked negative half-crown example.

[Tax Code § 146(1) and (3)](https://www.zakonyprolidi.cz/cs/2009-280#p146) covers rounding tax upwards to whole crowns, precision for rate and currency calculations and the prohibition on successive rounding. It does not say which integer to enter for a taxable base of −20.50. [Czech VAT Act § 76(3)](https://www.zakonyprolidi.cz/cs/2004-235#p76) and [VAT Directive Articles 175(1) and 250(1)](https://eur-lex.europa.eu/legal-content/EN/TXT/?uri=CELEX:02006L0112-20250414) distinguish the upward rounding of a deductible percentage from the contents of a return.

The Court of Justice left VAT rounding methods to Member States subject to fiscal neutrality and proportionality in [Koninklijke Ahold, C‑484/06, paragraphs 36–38 and ruling 1](https://eur-lex.europa.eu/legal-content/EN/TXT/PDF/?uri=CELEX%3A62006CJ0484). In [J D Wetherspoon, C‑302/07, rulings 1–2](https://eur-lex.europa.eu/legal-content/EN/TXT/HTML/?uri=CELEX%3A62007CJ0302) the Court allowed a national rule rounding VAT up from half the smallest currency unit and left the stage of rounding to national authorities. Neither judgment prescribes a signed whole-crown rounding rule for a Czech return field.

[Accounting software guidance](https://www.stormware.cz/podpora/faq/tisk.aspx?id=1915) corroborates mathematical rounding in practice. Confirmation still requires Czech instructions or an official worked example that distinguishes −20 from −21 for a line total of −20.50.

## Current implementation

[rounded](../../../../../support/tax/countries/cz/vat/return_totals.go#L12), [returnXML](../../../../../support/tax/countries/cz/vat/epo_forms.go#L55), [EPO](../../../../../support/tax/countries/cz/vat/epo.go#L44)

The summary checks the exact aggregate for each line before rescaling. A negative half-crown tie such as −20.50 triggers a review notice. The exported value remains −21. Neither −20.49 nor −20.51 triggers the notice. [Summary](../../../../../support/tax/countries/cz/vat/return_totals.go) · [Quarter and month data](../../../../../actions/vat_statements.go) · [Filing review](../../../../../resources/js/pages/VatStatements/Index.tsx)

## Formula and rounding

Round each line total to crowns with ties away from zero. Summaries use the rounded lines.

## Expected calculation and worked example

Two domestic documents each contribute CZK 10.25 of taxable base and CZK 2.15 of VAT to line 1. The totals of 20.50 and 4.30 become 21 and 4. With both signs reversed, the app exports −21 and −4 and flags the base for review. Rounding each base separately would lose one crown in either direction.

## Edge cases

A line sum of 99,999,999,999,999.50 rounds to 100,000,000,000,000. EPO export rejects the fifteen-digit result before writing XML. The same limit applies to summaries.

## Tests

[Scenario review](../../../vat-audit.md#register-coverage) · 24 December 2026

[Rounding](../../../../../support/tax/countries/cz/vat/return_totals_test.go#L10), [carry across the field limit](../../../../../support/tax/countries/cz/vat/epo_forms_test.go#L94) and [overflow in a sum of valid fields](../../../../../support/tax/countries/cz/vat/epo_forms_test.go#L114).

[Two-document sign reversal](../../../../../support/tax/countries/cz/vat/return_totals_test.go#L104) · [Boundary examples](../../../../../support/tax/countries/cz/vat/return_totals_test.go) · [XML consistency](../../../../../tests/feature/vat_statements_test.go) · [Browser periods](../../../../../tests/e2e/tests/vat-statements.spec.ts)
