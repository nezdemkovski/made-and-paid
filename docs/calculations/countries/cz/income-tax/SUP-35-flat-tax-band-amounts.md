# SUP-35 · Flat-tax band amounts

[Register](../../../README.md) · [Czechia / income tax](../../../support.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Select the monthly components used for each levy in the estimate.

## Legal basis

**Scope** 2025–27

The [Financial Administration tables](https://financnisprava.gov.cz/cs/dane/dane/dan-z-prijmu/pausalni-dan/informace-k-institutu-pausalni-dane-pro-rok) agree with all nine monthly component sets in the [year constants](../../../../../support/tax/countries/cz/incometax/constants.go#L64). First-band totals are 8,716, 9,162 and 9,661 CZK. Bands two and three remain 16,745 and 27,139. The [2026 reduction](https://financnisprava.gov.cz/cs/financni-sprava/media-a-verejnost/tiskove-zpravy-gfr/tiskove-zpravy-2026/poplatnikum-v-prvnim-pasmu-pausalniho-rezimu-snizeni-zalohy) applies retrospectively. The separate 2027 EET OFF case adds 1,400 to first-band tax. The comparison assumes a valid band and excludes eligibility and actual amounts already paid.

See [TAX-18](TAX-18-flat-tax-installments.md).

## Current implementation

[rules_2025.go](../../../../../support/tax/countries/cz/incometax/rules_2025.go#L15), [incometax.go](../../../../../support/tax/countries/cz/incometax/incometax.go#L90), [2026 parameters](../../../../../support/tax/countries/cz/incometax/rules_2026.go#L5), [2027 parameters](../../../../../support/tax/countries/cz/incometax/rules_2027.go#L5)

## Formula and rounding

Monthly amounts in CZK ordered as social, health and income tax. Band 1 uses (5473, 3143, 100) in 2025, (5756, 3306, 100) in 2026 and (6073, 3488, 100) in 2027 before [TAX-19](TAX-19-eet-off-surcharge.md). Bands 2 and 3 use (8191, 3591, 4963) and (12527, 5292, 9320). Empty band selects 1. A nonempty unknown map key yields three zeroes.

## Expected calculation and worked example

For 2026, band 1 uses 5,756 social, 3,306 health and 100 tax, totaling 9,162 CZK per month.

## Edge cases

Check that a nonempty invalid band is rejected before map lookup can yield three zeroes.

## Tests

[Scenario review](../../../income-tax-audit.md) · 24 December 2026

Related workflow: [taxes_test.go](../../../../../tests/feature/taxes_test.go). Coverage of the exact example and boundary above has not been established.
