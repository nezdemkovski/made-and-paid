# TAX-10 · Personal, spouse and EET credits

[Register](../../../README.md) · [Czechia / income tax](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 · [Income tax audit](../../../income-tax-audit.md)

## Purpose

Reduce calculated tax by the selected personal, spouse, student, preschool and EET credits.

## Legal basis

**Scope** 2025–27, with the supplied eligibility and payment data

[ITA §§ 35ba–35bb](https://www.zakonyprolidi.cz/cs/1992-586#p35ba) provide the basic and spouse credits. The [2027 text of §§ 35bc–35be](https://www.zakonyprolidi.cz/cs/1992-586/zneni-20270101#p35bc) adds student, preschool and first mandatory recorded sale credits.

## Current implementation

[Additional credits](../../../../../support/tax/countries/cz/incometax/credits.go#L36) · [Basic and spouse](../../../../../support/tax/countries/cz/incometax/credits.go#L65)

## Formula and rounding

Apply the 30,840 basic credit if selected and 2,070 per eligible spouse month, doubled for ZTP/P. For 2027, add 335 per eligible student month and cap each qualifying preschool amount at 24,900. The first mandatory EET sale claim is the smaller of 5,000 and the positive part of 15% of business profit less 30,840. Tax after these credits cannot be negative.

## Expected calculation and worked example

On 240,000 of business profit in 2027, 36,000 less 30,840 leaves 5,160. Claiming the first mandatory sale credit leaves 160. On 500,000 with six student months and eligible fees of 30,000 and 1,000, basic, student and preschool credits leave 16,250 before EET.

## Edge cases

Claimants supply eligibility, including the household, child under three and spouse income conditions. Enter one preschool amount per child after any household allocation. The flat-regime EET OFF surcharge is separate.

## Tests

[Direct calculation](../../../../../support/tax/countries/cz/incometax/income_scenarios_test.go#L30) · [HTTP workflow](../../../../../tests/feature/income_estimate_test.go#L54)
