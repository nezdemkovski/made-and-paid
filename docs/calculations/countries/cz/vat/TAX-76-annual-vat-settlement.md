# TAX-76 · Annual VAT deduction settlement

[Register](../../../README.md) · [Czechia / vat](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the covered cases

**Code reviewed** 24 December 2026 · [Review history](../../../reviews.md#expression-review-and-corrections-on-24-december-2026)

## Purpose

Settle the annual mixed-use deduction on line 53 of the final 2026 return.

## Legal basis

[VAT Act § 76](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p76) · [Financial Administration instructions for lines 52, 53 and 63](https://financnisprava.gov.cz/assets/tiskopisy/5412_22.pdf#page=4). The covered case starts with a supplied whole-percent annual coefficient and prior whole-crown figures.

## Current implementation

[Final period](../../../../../support/tax/countries/cz/vat/return.go) · [Annual settlement](../../../../../support/tax/countries/cz/vat/annual_settlement.go) · [Deductions](../../../../../support/tax/countries/cz/vat/return_totals.go)

## Formula and rounding

Use 100% from 95% inclusive. Add the final mixed deduction base on line 46 to the prior base once. Apply the annual rate with GOBL and round to whole crowns. Subtract previous provisional claims and the final line 52 claim, then add the signed adjustment. Include that difference once in line 63.

## Expected calculation and worked example

At 94%, two bases of 210 yield 394.8, rounded to 395. Two provisional claims of 126 and an adjustment of −3 give a change of 140. With only the final claim and this change, line 63 is 266.

## Edge cases

At 95% the annual amount becomes 420. The provisional rate stays at 60%. The caller supplies the annual coefficient. Negative half-crown ties remain subject to [line rounding review](TAX-33-vat-return-line-rounding.md).

## Tests

[Zero, 70%, 94% and 95% in XML](../../../../../support/tax/countries/cz/vat/annual_settlement_test.go) · [Filing workflow](../../../../../tests/feature/vat_settlement_test.go)
