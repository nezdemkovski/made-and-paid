# DOC-32 · Booked payment total

[Register](../../README.md) · [Shared / payments](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep the document payment total synchronized with its payment records.

## Legal basis

**Scope** Czech transactions, December 2026

[Civil Code §§ 1908](https://www.zakonyprolidi.cz/cs/2012-89#p1908) and [1932](https://www.zakonyprolidi.cz/cs/2012-89#p1932) distinguish performance and allocation to costs, interest and principal. The database adds the amounts assigned to this document. The resulting 75 represents 75 of principal only when both payments belong entirely to that principal. Removing a stored row changes this sum without independently reversing a bank transfer.

## Current implementation

[syncPaidAmount](../../../../actions/payments.go#L162) updates the total and reads it back in one PostgreSQL statement.

## Formula and rounding

P = sum of document payments after insertion or removal. Empty sets give zero at the stored total’s scale.

## Expected calculation and worked example

Payments of 30 and 45 produce 75 paid. Removing the 30 payment leaves 45.

## Edge cases

Remove the final payment and verify zero at the original currency scale.

## Tests

Related scenarios: [test](../../../../tests/feature/invoice_payments_test.go#L45).
