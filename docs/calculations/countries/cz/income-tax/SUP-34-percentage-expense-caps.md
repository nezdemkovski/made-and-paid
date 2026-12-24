# SUP-34 · Percentage expense caps

[Register](../../../README.md) · [Czechia / income tax](../../../support.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Apply an annual cap only when one is configured for the selected rate.

## Legal basis

**Scope** 2025–27

[ITA § 7(7)](https://www.zakonyprolidi.cz/cs/1992-586#p7) specifies the same four annual caps as the [Financial Administration table](https://financnisprava.gov.cz/cs/dane/dane/dan-z-prijmu/fyzicke-osoby/podnikatel-osvc). For each supported rate the ceiling equals that rate applied to 2,000,000 CZK. At 80%, 60%, 40% and 30% the ceilings are 1,600,000, 1,200,000, 800,000 and 600,000 CZK respectively.

See [TAX-03](TAX-03-percentage-expense-allowance.md).

## Current implementation

[earnings.go](../../../../../support/tax/countries/cz/incometax/earnings.go#L64), [income_tax.go](../../../../../support/tax/countries/cz/income_tax.go#L31), [shared caps](../../../../../support/tax/countries/cz/incometax/constants.go#L62)

## Formula and rounding

Aggregate receipts by rate, including any balance assigned to the profile rate. Apply the annual ceiling once to each group. The [estimator](../../../../../support/tax/countries/cz/incometax/incometax.go#L74) rejects unsupported rates before applying the caps.

## Expected calculation and worked example

At 60% of 3,000,000 CZK the raw 1,800,000 is capped at 1,200,000, leaving 1,800,000 profit.

## Edge cases

Check [unsupported rates and negative allocations](../../../../../support/tax/countries/cz/incometax/income_scenarios_test.go#L157).

## Tests

[Scenario review](../../../income-tax-audit.md) · 24 December 2026

Related scenarios: [test](../../../../../support/tax/countries/cz/incometax/earnings_test.go#L10).
