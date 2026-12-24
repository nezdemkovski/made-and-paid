# DOC-53 · Tax document settlement count

[Register](../../README.md) · [Shared / payments](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Claim every selected tax document exactly once when issuing the settlement.

## Legal basis

This is an application rule for recording or validating amounts. It does not determine the legal effect of a payment.

## Current implementation

[invoice_settlements.go:106](../../../../actions/invoice_settlements.go#L106), [invoice_settlements.go:163](../../../../actions/invoice_settlements.go#L163), [invoice.go:287](../../../../models/invoice.go#L299), [invoice_build.go:194](../../../../actions/invoice_build.go#L194)

## Formula and rounding

Load eligible tax documents for the account in issue-date and ID order. Require the number returned to equal the number requested, check customer and currency and reject claims held by another invoice. Exclude the direct proforma advance from tax document IDs. An issued invoice releases its prior links and must claim exactly the requested count in the transaction. Drafts claim none.

## Expected calculation and worked example

Two eligible documents worth 100 and 81 supply 181 in advances. If another invoice already owns one, publication fails and the other document remains unclaimed.

## Edge cases

Two identical IDs reaching the lookup return one database row and fail the count check. A cancelled document cannot replace a missing row.

## Tests

Related scenarios include [api_invoices_test.go:266](../../../../tests/feature/api_invoices_test.go#L266), [invoice_advances_test.go:185](../../../../tests/feature/invoice_advances_test.go#L185), [invoice_advances_test.go:364](../../../../tests/feature/invoice_advances_test.go#L364).
