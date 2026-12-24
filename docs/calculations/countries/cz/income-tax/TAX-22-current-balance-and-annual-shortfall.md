# TAX-22 · Current balance and annual shortfall

[Register](../../../README.md) · [Czechia / income tax](../../../tax.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Distinguish a current surplus from the estimated annual amount still unpaid.

## Legal basis

**Scope** 2025–27

[ITA § 38ll](https://www.zakonyprolidi.cz/cs/1992-586#p38ll) governs the shared flat-rate account. The estimate does not determine the authority's posted debt.

[row](../../../../../support/tax/countries/cz/incometax/advances.go#L62) reports 300 due and 400 paid as −100 balance and +100 difference. Annual underpayment floors at zero, hiding a surplus in that field. Historical balances inherit [TAX-20](TAX-20-income-tax-advance-entry.md).

See [annual inputs, statute abbreviations and sources](../../../cz-income.md#period-and-source-conventions).

## Current implementation

[row](../../../../../support/tax/countries/cz/incometax/advances.go#L62)

## Formula and rounding

Balance = due − paid. Difference has the opposite sign. Annual underpayment = max(0, annual liability − all 12 advances). Rescale monetary fields to two decimals.

## Expected calculation and worked example

Current due of 300 and paid of 400 give balance −100 and difference +100. Annual due of 1,200 against 900 in advances leaves 300 unpaid.

## Edge cases

Check that annual overpayment floors the shortfall at zero.

## Tests

Related scenarios: [test](../../../../../tests/feature/taxes_test.go#L116).
