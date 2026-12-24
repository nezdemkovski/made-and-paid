# ACT-02 · Applied billing updates

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Count changed records before notifying the company.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[PropagateBillingDetails](../../../../actions/billing_propagation.go#L50)

## Formula and rounding

The applied billing change count sums affected invoice and estimate rows with matching VAT mode, including locked rows. Emit an event only for a nonzero count.

## Expected calculation and worked example

Updating three invoices and two quotes reports five affected records and emits an event.

## Edge cases

No affected row means no event.

## Tests

See [billing propagation](../../../../tests/feature/billing_propagation_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
