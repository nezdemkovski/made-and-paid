# TAX-03 · Percentage expense allowance

[Register](../../../README.md) · [Czechia / income tax](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 · [Income tax audit](../../../income-tax-audit.md)

## Purpose

Apply the selected expense cap before estimating profit.

## Legal basis

**Scope** 2025–27, with the supplied eligibility and payment data

[ITA § 7(7)](https://www.zakonyprolidi.cz/cs/1992-586#p7) and [Financial Administration guidance](https://financnisprava.gov.cz/cs/dane/dane/dan-z-prijmu/fyzicke-osoby/podnikatel-osvc) set a rate and limit for each class of receipts. [§ 38n](https://www.zakonyprolidi.cz/cs/1992-586#p38n) covers tax losses. Scaling annual category shares to a smaller year-to-date income is an estimate made by the application. The statutory check covers the category rates and annual ceilings.

## Current implementation

[Allowance](../../../../../support/tax/countries/cz/incometax/earnings.go#L64) · [Caps](../../../../../support/tax/countries/cz/incometax/constants.go#L62) · [Input validation](../../../../../models/tax.go#L149) · [Capped percentages](../../../../../support/tax/decimal/proportion.go#L88)

## Formula and rounding

Enter CZK receipts per category. Unallocated receipts use the profile rate. Combine amounts at the same rate before applying each annual cap. Sum the smaller of receipts times the rate and the cap for each category. Caps are 1,600,000 at 80%, 1,200,000 at 60%, 800,000 at 40% and 600,000 at 30%. Subtract expenses without flooring the displayed profit.

When declared receipts exceed available income, use the nonnegative income for the selected period. Multiply it by each category’s fraction of declared receipts and its percentage, then apply that category’s cap. Combine the fractions before rounding displayed expenses to two places, half away from zero. The [allocation helper](../../../shared/documents/DOC-05-proportional-allocation.md) avoids multiplying the two large monetary inputs directly.

## Expected calculation and worked example

With 200,000 in receipts, allocating 100,000 to crafts at 80% and leaving the balance at 60% gives 140,000 in expenses and 60,000 profit.

For CZK 2,000,000 available and annual category weights of 75% and 25%, the 80% and 40% rates give 1,200,000 + 200,000 = 1,400,000. The result holds when declared receipts total 10 trillion. At 60% and 30% in a 2 to 1 ratio, CZK 0.05 gives CZK 0.025 of expenses, displayed as CZK 0.03.

## Edge cases

If entered receipts exceed the ledger total, the snapshot scales each declared amount in proportion to available receipts. Reconcile this estimate with actual category totals before filing. Negative profit does not automatically create a loss carryforward.

## Tests

[Large annual weights and an exact half-cent](../../../../../support/tax/countries/cz/incometax/earnings_test.go#L55)

[Direct calculation](../../../../../support/tax/countries/cz/incometax/income_scenarios_test.go#L10) · [HTTP workflow](../../../../../tests/feature/income_estimate_test.go#L10)
