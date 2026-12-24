# WEB-16 · Remaining payment actions

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Offer payment actions on outstanding balances.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Exact decimal predicates](../../../../resources/js/lib/amount.ts) · [expense-row.tsx:153](../../../../resources/js/features/expenses/components/expense-row.tsx#L153), [Show.tsx:408](../../../../resources/js/pages/Expenses/Show.tsx#L408), [Show.tsx:112](../../../../resources/js/pages/PublicInvoices/Show.tsx#L112), [Show.tsx:791](../../../../resources/js/pages/Invoices/Show.tsx#L791), [invoice-payment-dialog.tsx:150](../../../../resources/js/features/invoices/components/invoice-payment-dialog.tsx#L150)

## Formula and rounding

Partial expense payment needs positive paid and remaining amounts plus permission. Expense detail shows the balance for a positive remainder unless marked paid. This display check does not authorize payment. Public invoice unpaid state uses positive remainder. Internal invoice detail tests remainder and overpayment separately.

## Expected calculation and worked example

With payment permission, 40 paid and 60 remaining qualify for the partial expense payment view.

## Edge cases

Check zero remaining with a positive overpayment.

## Tests

Related workflow: [expenses.spec.ts](../../../../tests/e2e/tests/expenses.spec.ts). Coverage of the exact example and boundary above has not been established.
