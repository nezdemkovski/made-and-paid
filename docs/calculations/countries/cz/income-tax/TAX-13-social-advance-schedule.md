# TAX-13 · Social advance schedule

[Register](../../../README.md) · [Czechia / income tax](../../../tax.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Prefill the monthly advance in effect for the chosen period.

## Legal basis

**Scope** 2026 ordinary minimum advances

[SOC § 14](https://www.zakonyprolidi.cz/cs/1992-589#p14) and [ČSSZ payment schedule](https://www.cssz.gov.cz/web/cz/osvc-v-kostce) distinguish 5,720 through June from 5,005 starting July.

[socialAdvancePeriods](../../../../../support/tax/countries/cz/incometax/schedule.go#L38) changes prefill in July. A higher prior assessment or a new-business exemption needs individual treatment.

See [annual inputs, statute abbreviations and sources](../../../cz-income.md#period-and-source-conventions).

## Current implementation

[socialAdvancePeriods](../../../../../support/tax/countries/cz/incometax/schedule.go#L38), [2026 monthly schedule](../../../../../support/tax/countries/cz/incometax/rules_2026.go#L14)

## Formula and rounding

Ordinary social advance prefill is 5,720 for January–June 2026 and 5,005 from July. The annual liability uses S independently of prefill.

## Expected calculation and worked example

The ordinary 2026 advance is 5,720 in June and 5,005 in July, totaling 10,725 for both months.

## Edge cases

Check that the January override does not replace the reduced advance.

## Tests

[Scenario review](../../../income-tax-audit.md) · 24 December 2026

Related scenarios: [test](../../../../../support/tax/countries/cz/incometax/schedule_test.go#L12).
