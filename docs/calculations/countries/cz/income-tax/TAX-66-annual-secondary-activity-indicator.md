# TAX-66 · Annual secondary activity indicator

[Register](../../../README.md) · [Czechia / income tax](../../../tax.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Show whether all counted social insurance months are secondary activity.

## Legal basis

**Scope** 2025–27

For 2025–27 [Pension Insurance Act § 9(6–9)](https://www.zakonyprolidi.cz/cs/1995-155#p9) distinguishes main and secondary activity by qualifying circumstances and month. The app summarizes supplied flags into one annual indicator. It cannot determine whether employment or another statutory condition actually applies.

## Current implementation

[incometax.go](../../../../../support/tax/countries/cz/incometax/incometax.go#L112)

## Formula and rounding

For ordinary estimates, [count months](../../../../../support/tax/countries/cz/incometax/insurance.go#L13) across the entire year, ignoring inactive and insured-leave months. Return true only if secondary months exceed zero and main months equal zero. The flat-tax branch returns before this assignment.

## Expected calculation and worked example

Two active secondary months and ten inactive months produce true. Changing December to active main work makes the flag false even in a February snapshot.

## Edge cases

A missing month defaults to active main work. With all months inactive the flag is false.

## Tests

See [insurance_test.go](../../../../../support/tax/countries/cz/incometax/insurance_test.go#L10) for related scenarios. The worked example and edge case are independent checks.
