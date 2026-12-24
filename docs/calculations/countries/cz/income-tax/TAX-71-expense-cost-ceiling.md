# TAX-71 · Expense cost ceiling

[Register](../../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Bound the explicit deductible cost entered for a Czech expense.

## Legal basis

[Income Taxes Act §§24–25](https://www.zakonyprolidi.cz/cs/1992-586#p24) addresses deductibility. The [VAT Act §75](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p75) and [§76](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p76) address proportional and reduced deductions. The input ceiling and intermediate rounding are application choices. Passing this check does not establish entitlement.

## Current implementation

[ExpenseCost.Ceiling](../../../../../support/tax/reports/expense_cost.go), [Override validation](../../../../../actions/expenses.go), [Reporting SQL](../../../../../support/reportquery/amounts.go)

## Formula and rounding

Start with the local total and add self-assessed VAT for reverse charge. For a payer, round VAT × business use / 100 to two decimals, then multiply that result by the coefficient / 100 and round again. Subtract the result. Both percentages default to 100. Ties round away from zero. A nonpayer subtracts zero.

## Expected calculation and worked example

For 1,210 CZK including VAT of 210, 40% use gives 84 and a 60% coefficient gives 50.40. The ceiling is 1,159.60. With 0.01 VAT and two 50% factors, each rounded step retains 0.01.

## Edge cases

A nonzero override must have the same sign and no greater magnitude. The car limit and nondeductible flag each block nonzero overrides. Zero is allowed.

## Tests

[Two-stage rounding and credits](../../../../../support/tax/reports/expense_cost_test.go), [Expense input and reporting](../../../../../tests/feature/income_expense_test.go)
