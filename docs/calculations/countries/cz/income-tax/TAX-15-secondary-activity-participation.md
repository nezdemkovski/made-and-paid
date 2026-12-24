# TAX-15 · Secondary activity participation

[Register](../../../README.md) · [Czechia / income tax](../../../tax.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Decide whether the secondary profit share attracts social insurance.

## Legal basis

**Scope** 2025–27, annual participation test with correct month flags

[Pension Act § 10(2–4)](https://www.zakonyprolidi.cz/cs/1995-155#p10) splits profit by months, sets a threshold of 2.4 times the unrounded wage product rounded up, then deducts a rounded-up twelfth per excluded month.

[socialContribution](../../../../../support/tax/countries/cz/incometax/insurance.go#L42) uses 111,736 / 117,521 / 123,991. Six secondary months in 2026 give 117,521 − 6 × 9,794 = 58,757. Equality qualifies. Voluntary participation bypasses the threshold.

See [annual inputs, statute abbreviations and sources](../../../cz-income.md#period-and-source-conventions).

## Current implementation

[socialContribution](../../../../../support/tax/countries/cz/incometax/insurance.go#L42), [2025 parameters](../../../../../support/tax/countries/cz/incometax/rules_2025.go#L8), [2026 parameters](../../../../../support/tax/countries/cz/incometax/rules_2026.go#L8), [2027 parameters](../../../../../support/tax/countries/cz/incometax/rules_2027.go#L8)

## Formula and rounding

No social months gives zero. Allocate profit by the proportion of secondary months among social months. Include the secondary share for voluntary participation or once it reaches 111,736 / 117,521 / 123,991 less 9,312 / 9,794 / 10,333 for each of the 12 months without secondary activity.

Amounts are in CZK. Annual triples follow 2025, 2026 and 2027 in that order. ↑ rounds up to a whole crown.

## Expected calculation and worked example

For six secondary months in 2026, the threshold is 117,521 − 6 × 9,794 = 58,757. A secondary share of 58,757 qualifies.

## Edge cases

Check one crown below the threshold with voluntary participation both off and on.

## Tests

[Scenario review](../../../income-tax-audit.md) · 24 December 2026

Related scenarios: [test](../../../../../support/tax/countries/cz/incometax/insurance_test.go#L45).
