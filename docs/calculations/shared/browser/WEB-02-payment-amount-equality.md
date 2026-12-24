# WEB-02 · Payment amount equality

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Recognize a payment covering the full remainder.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[amount.ts:6](../../../../resources/js/lib/amount.ts#L6), [invoice-payment-dialog.tsx:83](../../../../resources/js/features/invoices/components/invoice-payment-dialog.tsx#L83), [expense-payment-dialog.tsx:78](../../../../resources/js/features/expenses/components/expense-payment-dialog.tsx#L78)

## Formula and rounding

Canonical comparison removes leading integer zeros and trailing fractional zeros but retains the sign, including negative zero. Invalid values canonicalize to empty. Invoice and expense payment dialogs initially mark paid when the amount matches the remainder unless explicitly overridden.

## Expected calculation and worked example

“0010.00” and “10” match, so the initial paid option is on.

## Edge cases

Compare “-0” with “0” and check an explicit override.

## Tests

Related scenarios: [test](../../../../tests/e2e/tests/currency-precision.spec.ts#L8).
