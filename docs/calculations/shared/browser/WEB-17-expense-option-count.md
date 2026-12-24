# WEB-17 · Expense option count

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Summarize how many expense options differ from defaults.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[expense-form.tsx:174](../../../../resources/js/features/expenses/components/expense-form.tsx#L174), [invoice-form.tsx:203](../../../../resources/js/features/invoices/components/invoice-form.tsx#L203), [invoice-form.tsx:176](../../../../resources/js/features/invoices/components/invoice-form.tsx#L176)

## Formula and rounding

Count expense options differing from defaults by summing the alternate-account, non-bank and nondeductible flags. Match invoice series by type and unsettled tax documents by the selected contact.

## Expected calculation and worked example

An alternate account and a nondeductible expense paid by bank give a count of 2.

## Edge cases

Reset all three flags and check the count returns to zero.

## Tests

Related workflow: [expenses.spec.ts](../../../../tests/e2e/tests/expenses.spec.ts). Coverage of the exact example and boundary above has not been established.
