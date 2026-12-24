# TAX-07 · Retirement and care deductions

[Register](../../../README.md) · [Czechia / income tax](../../../tax.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Share one annual allowance across eligible savings and insurance products.

## Legal basis

**Scope** 2025–27, eligible amounts

[ITA § 15(5–7)](https://www.zakonyprolidi.cz/cs/1992-586#p15) and [Financial Administration guidance](https://financnisprava.gov.cz/cs/dane/dane/dan-z-prijmu/dotazy-a-odpovedi/dan-z-prijmu-fyzickych-osob/aktualne-k-dani-z-prijmu-fyzickych-osob-2025) give one 48,000 limit.

[Combined deduction](../../../../../support/tax/countries/cz/incometax/deductions.go#L99) caps 30,000 + 20,000 at 48,000. [The form asks for the deductible part](../../../../../resources/js/i18n/locales/cs/taxes.json#L126). The usual pension threshold of 1,700 per month must not be subtracted again. Eligibility depends on the certificate.

See [annual inputs, statute abbreviations and sources](../../../cz-income.md#period-and-source-conventions).

## Current implementation

[taxBase](../../../../../support/tax/countries/cz/incometax/deductions.go#L99), [2025 parameters](../../../../../support/tax/countries/cz/incometax/rules_2025.go#L13), [2026 parameters](../../../../../support/tax/countries/cz/incometax/rules_2026.go#L13), [2027 parameters](../../../../../support/tax/countries/cz/incometax/rules_2027.go#L14)

## Formula and rounding

Cap pension, life insurance, long-term care and investments together at 48,000. The function expects deductible contributions and does not subtract the displayed 1,700 threshold.

## Expected calculation and worked example

Eligible pension contributions of 30,000 plus life insurance of 20,000 yield a deduction of 48,000.

## Edge cases

Use a pension certificate already reporting only the deductible portion.

## Tests

[Scenario review](../../../income-tax-audit.md) · 24 December 2026

Related scenarios: [test](../../../../../support/tax/countries/cz/incometax/deductions_test.go#L17).
