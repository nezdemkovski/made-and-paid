# TAX-05 · Gift deduction threshold

[Register](../../../README.md) · [Czechia / income tax](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 · [Income tax audit](../../../income-tax-audit.md)

## Purpose

Limit qualifying gifts to the annual share of profit.

## Legal basis

**Scope** 2025–27, with the supplied eligibility and payment data

[ITA § 15(1)](https://www.zakonyprolidi.cz/cs/1992-586#p15) requires gifts above 2% of the applicable base or at least 1,000. The [temporary cap](https://financnisprava.gov.cz/cs/financni-sprava/novinky/novinky-2025/dary-a-dane-zvyseny-odpocet-prodlouzen) is 30% through 2026. The [2027 general cap](https://www.zakonyprolidi.cz/cs/1992-586/zneni-20270101#p15) is 15%.

## Current implementation

[Combined base](../../../../../support/tax/countries/cz/incometax/credits.go#L36) · [Gift test](../../../../../support/tax/countries/cz/incometax/deductions.go#L91)

## Formula and rounding

Use taxable wages plus the nonnegative sum of business profit and the supplied other base. Deduct eligible gifts only after testing the aggregate against this base. Apply the annual cap before flooring the reduced base to hundreds.

## Expected calculation and worked example

With 40,000 profit, 60,000 other taxable income and a gift of 801, neither eligibility test passes. Tax before credits stays at 15,000. On 40,000 alone the strict 2% test admits 801 but rejects 800.

## Edge cases

Eligibility of recipients and completeness of non-business income are user declarations. Enter amounts for the tax year once. Do not duplicate employment income under other income.

## Tests

[Direct calculation](../../../../../support/tax/countries/cz/incometax/income_scenarios_test.go#L86) · [HTTP workflow](../../../../../tests/feature/income_estimate_test.go#L10)
