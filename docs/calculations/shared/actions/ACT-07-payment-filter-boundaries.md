# ACT-07 · Payment filter boundaries

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Separate partial payments and excess payments from exact settlements.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[invoiceListFilters](../../../../actions/document_lists.go#L113)

## Formula and rounding

The underpayment filter requires a nonzero paid amount strictly below total minus advances. The invoice overpayment filter requires a positive [stored overpayment](../payments/DOC-33-outstanding-amounts-and-overpayments.md) after rounding. A negative payable is a refund and never an overpayment.

## Expected calculation and worked example

Total 100 less advances 30 leaves 70. Paid 69 is under, 70 is exact and 71 is over.

## Edge cases

At zero paid the underpayment predicate is false. An invoice of 100 with advances of 120 has a refund due of 20 and stays out of the overpayment list.

## Tests

[Refund and a genuine overpayment](../../../../tests/feature/payment_advances_cases_test.go#L69) · [Partial payment](../../../../tests/feature/invoice_filters_test.go#L89)
