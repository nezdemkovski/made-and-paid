# TAX-04 · Saved deduction amounts

[Register](../../../README.md) · [Czechia / income tax](../../../tax.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep only positive contributions when saving a deduction category.

## Legal basis

**Scope** 2025–27

[ITA § 15](https://www.zakonyprolidi.cz/cs/1992-586#p15) defines eligibility by category. Positive amounts alone do not establish eligibility.

[SaveTaxDeductions](../../../../../actions/taxes.go#L278) keeps 500 from inputs 0 and 500. Check corrected certificates separately.

See [annual inputs, statute abbreviations and sources](../../../cz-income.md#period-and-source-conventions).

## Current implementation

[positive](../../../../../actions/taxes.go#L268)

## Formula and rounding

Keep only positive deductions in each category, including mortgage interest.

## Expected calculation and worked example

A gifts list of 500, 0 and 900 saves two entries totaling 1,400.

## Edge cases

Check that removing every positive item clears the previous list.

## Tests

Related scenarios: [test](../../../../../tests/feature/taxes_test.go#L178).
