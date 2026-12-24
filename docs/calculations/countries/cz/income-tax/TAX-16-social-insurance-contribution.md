# TAX-16 · Social insurance contribution

[Register](../../../README.md) · [Czechia / income tax](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026, for the covered cases only

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Apply profit shares, minimum bases and the joint employment ceiling.

## Legal basis

**Scope** 2025–27, with the supplied eligibility and payment data

[SOC § 5b](https://www.zakonyprolidi.cz/cs/1992-589#p5b), [§ 7](https://www.zakonyprolidi.cz/cs/1992-589#p7) and [§ 15a](https://www.zakonyprolidi.cz/cs/1992-589#p15a) set the 55% minimum basis, 29.2% rate and joint 48-wage cap. [§ 14bb](https://www.zakonyprolidi.cz/cs/1992-589#p14bb) gives qualifying working pensioners 6.5% off the applicable base. See [ČSSZ lines 27–32](https://www.cssz.gov.cz/documents/20143/3378110/OSVC26%2BZad%C3%A1n%C3%AD%2Bpro%2Bprogram%C3%A1tory.pdf/06e942bc-e09d-486a-5e66-6af5525162f3#page=3).

For mixed activity in 2026, [ČSSZ instructions, pages 7–8, rows 22–27](https://www.cssz.gov.cz/documents/20143/3378110/OSVC26%2BZad%C3%A1n%C3%AD%2Bpro%2Bprogram%C3%A1tory.pdf/06e942bc-e09d-486a-5e66-6af5525162f3#page=7) apply the ceiling separately to the two 55% shares. An uninsured secondary activity has no entry in rows 25 and 26. The statutory minimum comparison follows [§ 5b(2)(c)](https://www.zakonyprolidi.cz/cs/1992-589#p5b).

## Current implementation

[Gross and net](../../../../../support/tax/countries/cz/incometax/insurance.go#L37) · [Discount](../../../../../support/tax/countries/cz/incometax/insurance.go#L61) · [Chosen annual base](../../../../../models/tax.go#L193)

## Formula and rounding

Allocate business profit between main and participating secondary activity. Round assessment shares up, apply minimums and take the higher of the resulting amount and the chosen whole-CZK annual base for an insured participant. Limit this amount to the ceiling remaining after employment. Round gross insurance up. Separately round up 6.5% of the capped base times claimed active months divided by all worked months, then subtract that discount.

For six main and six secondary months in 2026, secondary participation starts at 117,521 − 6 × 9,794 = 58,757 of secondary profit unless voluntarily insured earlier. Compare the sum of rounded assessment shares, the sum of applicable minimums, and the main minimum plus the rounded secondary share. Use the largest before applying the election and cap.

## Expected calculation and worked example

With six months of each activity and 400,004 profit, each share of 200,002 gives 110,001.10 rounded up to 110,002. The combined base is 220,004 and the contribution rounds up to 64,242. One ceiling on the combined profit would understate the contribution by one crown.

In 2026, 600,000 of profit gives a 330,000 base. A twelve-month claim cuts 96,360 by 21,450 to 74,910. With February on insured leave, zero profit and one qualifying month, the discount is 1,022 on 188,529 and the resulting amount is 54,029.

## Edge cases

A blank election uses the minimum. The election alone cannot enroll a nonparticipating secondary activity. CZK 500,000 elected with an employment base of CZK 2,050,416 leaves CZK 300,000 under the 2026 ceiling, giving CZK 87,600 before discounts. Verification covers the ordinary insurance calculation. Separate refund applications after final flat-tax settlement are outside this calculation.

## Tests

[Direct calculation](../../../../../support/tax/countries/cz/incometax/income_scenarios_test.go#L62) · [HTTP workflow](../../../../../tests/feature/income_estimate_test.go#L53) · [Mixed activity and exact participation boundary](../../../../../support/tax/countries/cz/incometax/insurance_matrix_test.go) · [Participation and cap](../../../../../support/tax/countries/cz/incometax/insurance_test.go#L125) · [Browser](../../../../../tests/e2e/tests/taxes.spec.ts#L157)
