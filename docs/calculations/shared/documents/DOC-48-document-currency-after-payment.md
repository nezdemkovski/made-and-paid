# DOC-48 · Document currency after payment

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep booked amounts in their original currency when a document changes.

## Legal basis

This is an application rule for recording or validating amounts. It does not determine the legal effect of a payment.

## Current implementation

[invoices.go:152](../../../../actions/invoices.go#L152), [expenses.go:345](../../../../actions/expenses.go#L345), [invoice_build.go:406](../../../../actions/invoice_build.go#L406), [expenses.go:258](../../../../actions/expenses.go#L258)

## Formula and rounding

Reject a nonempty replacement currency different from the current currency whenever the stored paid amount has a nonzero sign. This check compares the amount with zero independently of paid status. A permitted currency change initializes zero in the new currency’s precision.

## Expected calculation and worked example

A EUR 100 invoice with EUR 10 paid remains open but a switch to CZK is refused. A paid amount of −10 also blocks a switch.

## Edge cases

A zero paid amount passes this guard. Other restrictions such as existing advances and required exchange rates still apply.

## Tests

Related scenarios include [documents_test.go:9](../../../../tests/feature/documents_test.go#L9), [document_update_integrity_test.go:25](../../../../tests/feature/document_update_integrity_test.go#L25).
