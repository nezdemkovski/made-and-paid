# TAX-11 · Child credits and bonus

[Register](../../../README.md) · [Czechia / income tax](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 · [Income tax audit](../../../income-tax-audit.md)

## Purpose

Apply child credits in order and determine whether excess credit becomes a bonus.

## Legal basis

**Scope** 2025–27, with the supplied eligibility and payment data

[ITA § 35c](https://www.zakonyprolidi.cz/cs/1992-586#p35c) and [Financial Administration guidance](https://financnisprava.gov.cz/cs/dane/dane/dan-z-prijmu/fyzicke-osoby/obecne-informace) set benefit amounts, the minimum bonus and qualifying income. The [minimum wage](https://ppropo.mpsv.cz/xviii1minimalnimzdaanejnizsiurov) determines the annual gate.

## Current implementation

[Qualifying income](../../../../../support/tax/countries/cz/incometax/credits.go#L52) · [Bonus](../../../../../support/tax/countries/cz/incometax/credits.go#L78)

## Formula and rounding

Prorate annual amounts of 15,204, 22,320 and 27,840 for the first, second and subsequent children by eligible months. Double for ZTP/P. Use qualifying business receipts plus declared eligible employment income for the six-wage gate. Return a negative liability for a bonus of at least 100 when eligible.

## Expected calculation and worked example

For 2026, 100,000 business receipts and 40,000 eligible wages exceed 134,400. The basic credit clears the ordinary tax. One child for twelve months produces −15,204.

## Edge cases

Other taxable base affects gross tax but does not count towards this income gate. Enter children in the intended order. Reconcile any bonus already paid through payroll separately.

## Tests

[Direct calculation](../../../../../support/tax/countries/cz/incometax/income_scenarios_test.go#L41) · [HTTP workflow](../../../../../tests/feature/income_estimate_test.go#L10)
