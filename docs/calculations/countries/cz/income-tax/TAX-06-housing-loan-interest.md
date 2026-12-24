# TAX-06 · Housing loan interest

[Register](../../../README.md) · [Czechia / income tax](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026, for the covered cases only

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Apply the older and newer loan limits within one combined allowance.

## Legal basis

**Scope** 2025–27, with the supplied eligibility and payment data

[ITA § 15(3–4)](https://www.zakonyprolidi.cz/cs/1992-586#p15) and the [Financial Administration examples](https://financnisprava.gov.cz/cs/dane/dane/dan-z-prijmu/zamestnanci-zamestnavatele/dotazy-a-odpovedi/2022/aktualni-dotazy-a-odpovedi-k-dani-z) allow 300,000 for pre-2021 housing needs and 150,000 for those acquired from 2021. The combined household cap is 300,000.

## Current implementation

[Paid months](../../../../../support/tax/countries/cz/incometax/deductions.go#L60) · [Caps](../../../../../support/tax/countries/cz/incometax/deductions.go#L76) · [Calendar validation](../../../../../models/tax.go#L213)

## Formula and rounding

Count the union of calendar months with payments separately for older loans, newer loans and all loans. Prorate each limit by its month count divided by twelve. Deduct newer interest first, then older interest up to the remaining overall limit.

## Expected calculation and worked example

Two newer loans with 60,000 interest each cover January–June and July–December. Twelve distinct months allow 120,000. If both loans cover January–June only, the cap is 75,000.

## Edge cases

A duration is sufficient for one loan or a full year. Saving multiple positive loans requires explicit distinct months for each partial year. An ambiguous submission leaves the previous values intact. Older incomplete calendars can only give a lower bound until corrected. Verification assumes the household has already assigned the eligible interest to the claimant.

## Tests

[Direct calculation](../../../../../support/tax/countries/cz/incometax/income_scenarios_test.go#L20) · [HTTP workflow](../../../../../tests/feature/income_estimate_test.go#L10)
