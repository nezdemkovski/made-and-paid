# TAX-08 · Taxable base rounding

[Register](../../../README.md) · [Czechia / income tax](../../../tax.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Reduce profit by allowed deductions before applying tax rates.

## Legal basis

**Scope** 2025–27, rounding

[ITA § 16(2)](https://www.zakonyprolidi.cz/cs/1992-586#p16) rounds the reduced base down to hundreds.

[floorHundreds](../../../../../support/tax/countries/cz/incometax/deductions.go#L13) maps 10,099.99 to 10,000 after deductions. This check assumes a complete base.

See [annual inputs, statute abbreviations and sources](../../../cz-income.md#period-and-source-conventions).

## Current implementation

[taxBase](../../../../../support/tax/countries/cz/incometax/deductions.go#L91)

## Formula and rounding

Subtract all three deduction groups from profit, floor at zero, then round down to hundreds.

## Expected calculation and worked example

Profit of 100,099.99 less a 10,000 deduction leaves 90,099.99, rounded down to 90,000.

## Edge cases

Check that deductions above profit produce zero.

## Tests

[Scenario review](../../../income-tax-audit.md) · 24 December 2026

Related scenarios: [test](../../../../../support/tax/countries/cz/incometax/deductions_test.go#L17).
