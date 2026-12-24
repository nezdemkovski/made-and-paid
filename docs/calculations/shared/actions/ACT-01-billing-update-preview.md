# ACT-01 · Billing update preview

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show how many issued records can receive new billing details.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[BillingPropagationCountsOf](../../../../actions/billing_propagation.go#L29)

## Formula and rounding

Billing update preview counts issued, undeleted invoices and estimates from the selected issue date inclusive. Compare supplier snapshot VAT mode with the current company. Group tax documents with ordinary invoices and count pro formas and corrections separately. The matching total includes locked records. Count locked matches only in the invoice table. Count differing modes separately. A missing SQL value satisfies neither comparison.

## Expected calculation and worked example

Two matching invoices, one locked, and a quote in a different VAT mode give 2 matches, 1 locked and 1 other mode.

## Edge cases

A missing VAT mode matches neither group.

## Tests

See [billing propagation](../../../../tests/feature/billing_propagation_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
