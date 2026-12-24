# TAX-03 · Percentage expense allowance

[Register](../../../README.md) · [Czechia / income tax](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 · [Income tax audit](../../../income-tax-audit.md)

## Purpose

Apply the selected expense cap before estimating profit.

## Legal basis

**Scope** 2025–27, with the supplied eligibility and payment data

[ITA § 7(7)](https://www.zakonyprolidi.cz/cs/1992-586#p7) and [Financial Administration guidance](https://financnisprava.gov.cz/cs/dane/dane/dan-z-prijmu/fyzicke-osoby/podnikatel-osvc) set a rate and limit for each class of receipts. [§ 38n](https://www.zakonyprolidi.cz/cs/1992-586#p38n) covers tax losses.

## Current implementation

[Allowance](../../../../../support/tax/countries/cz/incometax/earnings.go#L64) · [Caps](../../../../../support/tax/countries/cz/incometax/constants.go#L62) · [Input validation](../../../../../models/tax.go#L245)

## Formula and rounding

Enter CZK receipts per category. Unallocated receipts use the profile rate. Combine amounts at the same rate before applying each annual cap. Sum the smaller of receipts times the rate and the cap for each category. Caps are 1,600,000 at 80%, 1,200,000 at 60%, 800,000 at 40% and 600,000 at 30%. Subtract expenses without flooring the displayed profit.

## Expected calculation and worked example

With 200,000 in receipts, allocating 100,000 to crafts at 80% and leaving the balance at 60% gives 140,000 in expenses and 60,000 profit.

## Edge cases

If entered receipts exceed the ledger total, the snapshot scales each declared amount in proportion to available receipts. Reconcile this estimate with actual category totals before filing. Negative profit does not automatically create a loss carryforward.

## Tests

[Direct calculation](../../../../../support/tax/countries/cz/incometax/income_scenarios_test.go#L10) · [HTTP workflow](../../../../../tests/feature/income_estimate_test.go#L10)
