# UI-208 · Payment dialog balance visibility

[Register](../../README.md) · [Browser and templates](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 at `8e85d69`

## Purpose

Explain when the payment summary shows an additional remaining amount next to the document total.

## Legal basis

This is a product rule for the user interface.

## Current implementation

[Exact decimal predicates](../../../../resources/js/lib/amount.ts) · [Invoice summary](../../../../resources/js/features/invoices/components/invoice-payment-dialog.tsx#L154) · [Expense summary](../../../../resources/js/features/expenses/components/expense-payment-dialog.tsx#L124) · [Shared fields](../../../../resources/js/features/payments/components/payment-fields.tsx#L22)

## Formula and rounding

Always format the document total in its own currency. In the invoice dialog check the stored paid amount as exact decimal text and include the stored remaining amount only when that paid amount is positive. The expense dialog supplies only the total to the summary. It still uses the stored balance to initialize the payment input.

## Expected calculation and worked example

A EUR 100 invoice with EUR 40 paid and EUR 60 remaining displays 100 and 60 in the summary. The corresponding expense shows 100 in the summary and starts the input at 60.

## Edge cases

A positive balance alone cannot enable the invoice summary field. This check is distinct from [payment actions](WEB-16-remaining-payment-actions.md) and [amount equality](WEB-02-payment-amount-equality.md).

## Tests

[Invoice payment](../../../../tests/e2e/tests/invoices.spec.ts#L74) and [expense payment](../../../../tests/e2e/tests/expenses.spec.ts#L140) exercise the dialogs. These scenarios do not assert both summary variants after a partial payment.
