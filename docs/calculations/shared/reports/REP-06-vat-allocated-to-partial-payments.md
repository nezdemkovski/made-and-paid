# REP-06 · VAT allocated to partial payments

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Avoid deducting a document's VAT more than once as payments arrive.

## Legal basis

**Review on 23 December 2026** · Allocating VAT first is a cash-report convention. On a 121 gross invoice with 21 VAT the first 10 paid are all allocated to VAT. [VAT Act § 20a](https://www.zakonyprolidi.cz/cs/2004-235#p20a) concerns when liability arises and [VAT Act § 37](https://www.zakonyprolidi.cz/cs/2004-235#p37) concerns the tax calculation. Neither supplies a VAT-first ordering for this report. Keep this split out of the statutory tax calculation.

## Current implementation

[SplitLocalPayment](../../../../support/tax/reports/payments.go#L22), [payment history window](../../../../support/reportquery/payments.go#L24)

## Formula and rounding

Ordinary invoice payments cover VAT first. For advances, see [REP-07](REP-07-linked-payment-tax-source.md). Given prior payments P and payment A, allocated VAT = clamp(P + A) − clamp(P), bounded by zero and document VAT in either order. Net = A − allocated VAT. P includes earlier periods, ordered by payment date then ID.

## Expected calculation and worked example

With VAT 210 and 150 previously paid, a new payment of 100 covers 60 VAT and 40 net.

## Edge cases

Check two payments on the same day and a prior payment in the previous year.

## Tests

[Refund in two EUR instalments](../../../../tests/feature/reports_test.go#L710) checks that a change in the exchange rate affects the net result once the entire original CZK VAT has been reversed.

See [earlier payments, refunds and date ordering](../../../../tests/feature/report_amounts_test.go#L90).

Direct coverage in [refunds and VAT reversal](../../../../support/tax/reports/payments_test.go#L35).

Related suite examples: [payment currencies](../../../../tests/feature/reports_test.go#L80), [ordering](../../../../tests/feature/reports_test.go#L505), [year boundaries](../../../../tests/feature/reports_test.go#L557), [advances](../../../../tests/feature/reports_test.go#L582).
