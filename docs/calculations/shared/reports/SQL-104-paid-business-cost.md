# SQL-104 · Paid business cost

[Register](../../README.md) · [Reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Recognize an explicitly declared local business cost as payments arrive, even when the document and reporting currencies differ.

## Legal basis

[Income Taxes Act § 7b](https://www.zakonyprolidi.cz/cs/1992-586#p7b) and [§ 24](https://www.zakonyprolidi.cz/cs/1992-586#p24) provide the Czech recordkeeping and substantiation context. The allocation of a declared cost across payments is an application convention. See [REP-03](REP-03-reportable-expenses.md) for basis selection.

## Current implementation

[Payment history](../../../../support/reportquery/payment_history.go) and [net payment query](../../../../support/reportquery/payments.go) select the previous, current and total amounts in document currency and the declared cost in reporting currency. The [ledger row](../../../../actions/report_ledger.go) feeds the [mapping](../../../../actions/report_payments.go), which delegates to [PaymentCost.ShareAfter](../../../../support/tax/reports/payment_cost.go) and [decimal.ProportionAt](../../../../support/tax/decimal/proportion.go).

## Formula and rounding

For each document, order payments by payment date then ID. Sum all earlier original payments including those before the reporting window. Clamp the cumulative sum to the signed interval between zero and the document total. Multiply the declared cost by that bounded sum and divide by the document total. Use the GOBL decimal helpers to round the final share once, half away from zero at the reporting currency scale. Subtract the rounded share before payment from the rounded share after payment. Never round the fraction first.

## Expected calculation and worked example

For a CZK 6 expense with CZK 3.03 declared cost, December's payment of 5 gives 3.03 × 5 ÷ 6 = 2.525, rounded to 2.53. January's payment of 1 adds 3.03 − 2.53 = 0.50. Dividing 5 by 6 first in SQL gave a share just below the half-cent boundary.

## Edge cases

The signed clamp handles credits and refunds, including reversal of an overpayment. A zero denominator allocates zero. An absent override leaves the ordinary VAT-based path in use. An explicit zero takes precedence. The issued basis recognizes the entire declared cost on issue.

## Tests

[Cross-year half-cent and issued-basis results](../../../../tests/feature/income_expense_test.go), [currency scales and negative shares](../../../../support/tax/reports/payment_cost_test.go), [overpayments and refunds](../../../../support/tax/reports/settlement_reconciliation_test.go), [payment ordering and date windows](../../../../tests/feature/report_amounts_test.go).
