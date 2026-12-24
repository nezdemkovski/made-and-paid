# MOD-22 · Czech expense percentage choices

[Register](../../../README.md) · [Czechia / income tax](../../../backend.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Restrict percentage-based expenses to configured bands.

## Legal basis

**Scope** 2025–27

[ITA § 7(7)](https://www.zakonyprolidi.cz/cs/1992-586#p7) and the [Financial Administration guidance](https://financnisprava.gov.cz/cs/dane/dane/dan-z-prijmu/fyzicke-osoby/podnikatel-osvc) give 80% for farming and craft trades, 60% for other trades, 40% for other qualifying independent activity and 30% for rental of business assets. The four choices match. The default of 60% is a product choice that requires confirmation of the activity.

See [TAX-03](TAX-03-percentage-expense-allowance.md).

## Current implementation

[Choices](../../../../../models/tax.go#L54), [validation](../../../../../actions/taxes.go#L43), [default](../../../../../actions/taxes.go#L327)

## Formula and rounding

Czech flat-rate expense settings accept 80, 60, 40 or 30 percent. Missing settings default to 60 percent. This explains why [SUP-34](SUP-34-percentage-expense-caps.md)'s unknown percentage case is outside the normal settings form.

## Expected calculation and worked example

An unset percentage defaults to 60. An explicit 40 is allowed.

## Edge cases

A 50 percent input is outside the form choices.

## Tests

[Scenario review](../../../income-tax-audit.md) · 24 December 2026

[Tax profile choices](../../../../../tests/feature/taxes_test.go#L216) checks the default of 60, all four options, saving 40 and a validation error for 50.
