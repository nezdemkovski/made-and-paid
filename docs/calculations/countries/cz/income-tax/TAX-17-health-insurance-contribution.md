# TAX-17 · Health insurance contribution

[Register](../../../README.md) · [Czechia / income tax](../../../tax.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Apply the health rate to the larger of the profit share and the applicable minimum.

## Legal basis

**Scope** 2025–27, given eligible months

[HI §§ 2 and 3a](https://www.zakonyprolidi.cz/cs/1992-592#p2) require 13.5% of the larger of half the business base and the applicable minimum, rounded up.

[healthContribution](../../../../../support/tax/countries/cz/incometax/insurance.go#L65) gives 40,500 for 600,000 profit in 2026. Month selection is reviewed separately in [TAX-14](TAX-14-insurance-month-counts.md).

See [annual inputs, statute abbreviations and sources](../../../cz-income.md#period-and-source-conventions).

## Current implementation

[healthContribution](../../../../../support/tax/countries/cz/incometax/insurance.go#L65), [2025 parameters](../../../../../support/tax/countries/cz/incometax/rules_2025.go#L7), [2026 parameters](../../../../../support/tax/countries/cz/incometax/rules_2026.go#L7), [2027 parameters](../../../../../support/tax/countries/cz/incometax/rules_2027.go#L7)

## Formula and rounding

Health contribution = ↑(13.5% × max(50% of profit, 50% W × health minimum months)).

Amounts are in CZK. Annual triples follow 2025, 2026 and 2027 in that order. ↑ rounds up to a whole crown.

## Expected calculation and worked example

For 600,000 profit and 12 minimum months in 2026, 300,000 exceeds the minimum of 293,802, giving 40,500 at 13.5%.

## Edge cases

Check zero minimum months with positive profit.

## Tests

[Scenario review](../../../income-tax-audit.md) · 24 December 2026

Related scenarios: [test](../../../../../support/tax/countries/cz/incometax/contributions_test.go#L61).
