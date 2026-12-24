# SUP-33 · Signed deduction inputs

[Register](../../../README.md) · [Czechia / income tax](../../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Show what the estimate helper actually adds after upstream filtering.

## Legal basis

**Scope** 2025–27

[ITA § 23](https://www.zakonyprolidi.cz/cs/1992-586#p23) determines which income and expenses enter the tax base. Signed addition is a shared arithmetic operation. A negative correction reduces the sum, but eligibility depends on the caller and the underlying transaction.

See [TAX-04](TAX-04-saved-deduction-amounts.md).

## Current implementation

[earnings.go](../../../../../support/tax/countries/cz/incometax/earnings.go#L9), [records.go](../../../../../support/tax/countries/cz/records.go#L78)

## Formula and rounding

The estimate helper sums signed inputs, including zero and negative entries. [TAX-04](TAX-04-saved-deduction-amounts.md) describes filtering upstream. Direct calls to sumMoney do not repeat that filtering.

## Expected calculation and worked example

Directly summing 1,000, −200 and 0 in the helper gives 800.

## Edge cases

Check whether a negative saved deduction can reach this helper.

## Tests

Related scenarios: [test](../../../../../support/tax/countries/cz/incometax/deductions_test.go#L56).
