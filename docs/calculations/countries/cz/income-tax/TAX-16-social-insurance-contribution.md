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

## Current implementation

[Gross and net](../../../../../support/tax/countries/cz/incometax/insurance.go#L37) · [Discount](../../../../../support/tax/countries/cz/incometax/insurance.go#L61) · [Chosen annual base](../../../../../models/tax.go#L193)

## Formula and rounding

Allocate business profit between main and participating secondary activity. Round assessment shares up, apply minimums and take the higher of the resulting amount and the chosen whole-CZK annual base for an insured participant. Limit this amount to the ceiling remaining after employment. Round gross insurance up. Separately round up 6.5% of the capped base times claimed active months divided by all worked months, then subtract that discount.

## Expected calculation and worked example

In 2026, 600,000 of profit gives a 330,000 base. A twelve-month claim cuts 96,360 by 21,450 to 74,910. With February on insured leave, zero profit and one qualifying month, the discount is 1,022 on 188,529 and the resulting amount is 54,029.

## Edge cases

A blank election uses the minimum. The election alone cannot enroll a nonparticipating secondary activity. CZK 500,000 elected with an employment base of CZK 2,050,416 leaves CZK 300,000 under the 2026 ceiling, giving CZK 87,600 before discounts. Verification covers the ordinary insurance calculation. Separate refund applications after final flat-tax settlement are outside this calculation.

## Tests

[Direct calculation](../../../../../support/tax/countries/cz/incometax/income_scenarios_test.go#L62) · [HTTP workflow](../../../../../tests/feature/income_estimate_test.go#L53) · [Participation and cap](../../../../../support/tax/countries/cz/incometax/insurance_test.go#L125) · [Browser](../../../../../tests/e2e/tests/taxes.spec.ts#L157)
