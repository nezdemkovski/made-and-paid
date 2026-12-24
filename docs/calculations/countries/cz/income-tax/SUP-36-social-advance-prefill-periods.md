# SUP-36 · Social advance prefill periods

[Register](../../../README.md) · [Czechia / income tax](../../../support.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Populate ordinary and reduced monthly advance suggestions from the year schedule.

## Legal basis

**Scope** 2025–27

[SOC § 14](https://www.zakonyprolidi.cz/cs/1992-589#p14) sets the basis for social advances. For main activity the ordinary and reduced minimums are [4,759 and 3,399 in 2025](https://www.cssz.gov.cz/documents/20143/2860132/OSV%C4%8C24%2BTabulka%2Bminim.pdf/d51268cf-77a9-4b9c-26ee-26f6a865d948). The [ČSSZ schedule](https://www.cssz.gov.cz/web/cz/osvc-v-kostce) changes the ordinary amount from 5,720 to 5,005 in July 2026 while the reduced minimum stays 3,575. For 2027 the [wage inputs](https://www.zakonyprolidi.cz/cs/2026-177#p1) give 51,663. Rounding the 35% and 25% bases up, then rounding 29.2% of each up, gives 5,281 and 3,772. The schedule matches those minimums for people required to pay them. Actual assessments and exemptions are separate.

See [TAX-13](TAX-13-social-advance-schedule.md).

## Current implementation

[Monthly expansion](../../../../../support/tax/countries/cz/social_prefill.go) · [schedule.go](../../../../../support/tax/countries/cz/incometax/schedule.go#L38), [records.go](../../../../../support/tax/countries/cz/records.go#L40), [2026 monthly schedule](../../../../../support/tax/countries/cz/incometax/rules_2026.go#L14)

## Formula and rounding

An empty social prefill schedule creates one January step. Each step uses the ordinary minimum unless explicitly overridden. Reduced prefill uses the reduced minimum if available, otherwise the ordinary minimum. Missing year details omit the schedule.

## Expected calculation and worked example

For 2026 the ordinary suggestion changes from 5,720 CZK in June to 5,005 CZK in July.

## Edge cases

Check that an empty schedule still yields a January entry.

## Tests

[Scenario review](../../../income-tax-audit.md) · 24 December 2026

Related scenarios: [test](../../../../../support/tax/countries/cz/cz_test.go#L158).
