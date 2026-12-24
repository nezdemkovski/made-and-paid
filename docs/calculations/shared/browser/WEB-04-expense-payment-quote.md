# WEB-04 · Expense payment quote

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Avoid replacing a current amount with a stale conversion.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[expense-payment-dialog.tsx:82](../../../../resources/js/features/expenses/components/expense-payment-dialog.tsx#L82)

## Formula and rounding

Request an expense payment quote only for a foreign account in local currency with amount and paid date but no entered account amount. Accept only the same expense, date and normalized amount and a nonempty local result.

## Expected calculation and worked example

A quote requested for 50 on 5 May returns after the amount changes to 60. Ignore it.

## Edge cases

Enter an account amount manually before requesting a quote.

## Tests

Related workflow: [payment-accounts.spec.ts](../../../../tests/e2e/tests/payment-accounts.spec.ts). Coverage of the exact example and boundary above has not been established.
