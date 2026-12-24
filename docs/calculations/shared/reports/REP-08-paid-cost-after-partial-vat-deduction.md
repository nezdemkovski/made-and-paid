# REP-08 · Paid cost after partial VAT deduction

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026 · [Scenario corrections](../../reviews.md#scenario-corrections)

## Purpose

Attribute unrecoverable self-assessed tax to the paid proportion.

## Legal basis

**Review on 23 December 2026** · Czech rules in force in December 2026.

[VAT Act § 73](https://www.zakonyprolidi.cz/cs/2004-235#p73) governs when deduction conditions are met. [§ 75](https://www.zakonyprolidi.cz/cs/2004-235#p75) addresses proportional use. Neither makes payment-by-payment rounding a rule for allocating unrecoverable VAT. [GFŘ D-59, page 26](https://financnisprava.gov.cz/assets/cs/prilohy/d-sprava-dani-a-poplatku/Pokyn_GFR-D-59.pdf#page=26) addresses treatment of unrecoverable tax and capitalization. The paid-basis income estimate consumes this report directly.

The check covers conservation of the known unrecoverable amount under the paid report convention.

## Current implementation

[SelfAssessedCost.Share](../../../../support/tax/reports/self_assessed_cost.go#L26), [payment SQL](../../../../support/reportquery/payments.go#L33), [Proportion](../../../../support/tax/decimal/proportion.go#L15), [income estimate](../../../../actions/taxes.go#L370), [payment mapping](../../../../actions/report_payments.go#L26)

## Formula and rounding

Clamp cumulative payments to the interval between zero and the signed document total. Round the corresponding share of unrecoverable VAT before and after the payment, then add their difference to cost.

## Expected calculation and worked example

For a cost of 1 and VAT of 0.21, payments of 0.50 allocate 0.11 then 0.10. Total cost is 1.21.

## Edge cases

Test both signs, a zero denominator, overpayment and reversal of excess cash.

## Tests

[settlement_reconciliation_test.go](../../../../support/tax/reports/settlement_reconciliation_test.go) · [self_assessed_cost_test.go](../../../../support/tax/reports/self_assessed_cost_test.go) · [report_amounts_test.go](../../../../tests/feature/report_amounts_test.go)
