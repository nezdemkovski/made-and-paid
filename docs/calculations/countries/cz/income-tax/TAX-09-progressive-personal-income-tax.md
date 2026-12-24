# TAX-09 · Progressive personal income tax

[Register](../../../README.md) · [Czechia / income tax](../../../tax.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Split the rounded base between the ordinary and higher tax rates.

## Legal basis

**Scope** 2025–27, annual standard base

[ITA § 16](https://www.zakonyprolidi.cz/cs/1992-586#p16) applies 15% through 36W and 23% above. [Tax Code § 146](https://www.zakonyprolidi.cz/cs/2009-280#p146) rounds tax up to crowns.

[incomeTax](../../../../../support/tax/countries/cz/incometax/credits.go#L55) uses 1,676,052 / 1,762,812 / 1,859,868. In 2026 a rounded base of 1,762,900 gives ceil(264,421.80 + 20.24) = 264,443 before credits.

W is the annual schedule’s average monthly wage.

See [annual inputs, statute abbreviations and sources](../../../cz-income.md#period-and-source-conventions).

## Current implementation

[incomeTax](../../../../../support/tax/countries/cz/incometax/credits.go#L55), [2025 parameters](../../../../../support/tax/countries/cz/incometax/rules_2025.go#L9), [2026 parameters](../../../../../support/tax/countries/cz/incometax/rules_2026.go#L9), [2027 parameters](../../../../../support/tax/countries/cz/incometax/rules_2027.go#L9)

## Formula and rounding

Zero months gives zero tax. Otherwise ↑(15% of the base up to 1,676,052 / 1,762,812 / 1,859,868 + 23% of the excess).

Amounts are in CZK. Annual triples follow 2025, 2026 and 2027 in that order. ↑ rounds up to a whole crown.

## Expected calculation and worked example

In 2026 a base of 1,762,900 gives 15% of 1,762,812 plus 23% of 88, rounded up to 264,443 before credits.

## Edge cases

Check a zero-month estimate and the first hundred above the annual threshold.

## Tests

[Scenario review](../../../income-tax-audit.md) · 24 December 2026

Direct coverage in [the progressive rate boundary](../../../../../support/tax/countries/cz/incometax/credits_test.go#L51).

Related scenarios: [test](../../../../../support/tax/countries/cz/incometax/schedule_test.go#L22).
