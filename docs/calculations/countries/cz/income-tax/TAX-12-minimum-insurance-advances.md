# TAX-12 · Minimum insurance advances

[Register](../../../README.md) · [Czechia / income tax](../../../tax.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Calculate standard and reduced monthly minimum payments from the annual wage.

## Legal basis

**Scope** 2025–27, standard minimums

[SOC §§ 7 and 14](https://www.zakonyprolidi.cz/cs/1992-589#p14) and [HI §§ 2 and 3a](https://www.zakonyprolidi.cz/cs/1992-592#p3a) give the rates. [VZP confirms 3,488 in 2027](https://www.vzp.cz/o-nas/tiskove-centrum/otazky-tydne/platby-zdravotniho-pojisteni-v-roce-2027).

[minimums](../../../../../support/tax/countries/cz/incometax/schedule.go#L16) rounds 35% or 25% of W up before applying 29.2%, then rounds up again. Health uses 13.5% of half W, rounding only the contribution up. For 2027 this gives 5,281 / 3,772 / 3,488. See [TAX-13](TAX-13-social-advance-schedule.md) for the transition.

W is the annual schedule’s average monthly wage.

See [annual inputs, statute abbreviations and sources](../../../cz-income.md#period-and-source-conventions).

## Current implementation

[minimums](../../../../../support/tax/countries/cz/incometax/schedule.go#L16), [2025 parameters](../../../../../support/tax/countries/cz/incometax/rules_2025.go#L6), [2026 parameters](../../../../../support/tax/countries/cz/incometax/rules_2026.go#L6), [2027 parameters](../../../../../support/tax/countries/cz/incometax/rules_2027.go#L6)

## Formula and rounding

Average wage W = 46,557 / 48,967 / 51,663. Minimum social base S = ↑(35% W), reduced S = ↑(25% W). Social advance = ↑(29.2% S). Health base = 50% W without rounding, advance = ↑(13.5% of that base).

Amounts are in CZK. Annual triples follow 2025, 2026 and 2027 in that order. ↑ rounds up to a whole crown.

## Expected calculation and worked example

In 2026, 35% of 48,967 rounds up to a social base of 17,139. At 29.2% the advance rounds up to 5,005 before any period override.

## Edge cases

Check that the health base retains half a crown before applying its rate.

## Tests

[Scenario review](../../../income-tax-audit.md) · 24 December 2026

Related scenarios: [test](../../../../../support/tax/countries/cz/incometax/schedule_test.go#L22).
