# ACT-08 · Status filter cutoffs

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Use the business date to classify unpaid documents.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[status predicates](../../../../actions/exports.go#L206), [overdueInvoiceIn](../../../../actions/live_documents.go#L8)

## Formula and rounding

Overdue invoices are open or sent with due date before today. An open expense without a due date stays open. An open estimate expires strictly before today, otherwise sent_at distinguishes sent from open.

## Expected calculation and worked example

On March 2 an open invoice due March 1 is overdue. One due March 2 is not.

## Edge cases

An open expense without a due date stays open.

## Tests

See [invoice filters](../../../../tests/feature/invoice_filters_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
