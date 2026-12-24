# TAX-18 · Flat-tax installments

[Register](../../../README.md) · [Czechia / income tax](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 · [Income tax audit](../../../income-tax-audit.md)

## Purpose

Estimate the three fixed monthly components of the selected band.

## Legal basis

**Scope** 2025–27, with the supplied eligibility and payment data

[ITA § 38lk(4)](https://www.zakonyprolidi.cz/cs/1992-586#p38lk) counts months in the regime. [Official amounts](https://financnisprava.gov.cz/cs/dane/dane/dan-z-prijmu/pausalni-dan/informace-k-institutu-pausalni-dane-pro-rok) include the [2026 first-band reduction](https://financnisprava.gov.cz/cs/financni-sprava/media-a-verejnost/tiskove-zpravy-gfr/tiskove-zpravy-2026/poplatnikum-v-prvnim-pasmu-pausalniho-rezimu-snizeni-zalohy).

## Current implementation

[Band months](../../../../../support/tax/countries/cz/incometax/flattax.go#L17)

## Formula and rounding

Count months that are not marked outside the flat regime, once to the snapshot date and once across the year. Multiply each band component by its respective count. Keep payment dates separate from participation months.

## Expected calculation and worked example

Starting in April 2025, mark January–March outside the regime. Nine first-band installments give 49,257 social, 28,287 health and 900 income tax, or 78,444 in total.

## Edge cases

The ordinary inactivity flag does not determine legal membership in this regime. Payment timing and entitlement to join remain independent checks.

## Tests

[Direct calculation](../../../../../support/tax/countries/cz/incometax/income_scenarios_test.go#L75) · [HTTP workflow](../../../../../tests/feature/income_estimate_test.go#L41)
