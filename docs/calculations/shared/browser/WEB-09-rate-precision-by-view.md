# WEB-09 · Rate precision by view

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `8e85d69`

## Purpose

Show exchange rates at the precision appropriate to each view.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Exact decimal predicates](../../../../resources/js/lib/amount.ts) · [estimate-form.tsx:238](../../../../resources/js/features/estimates/components/estimate-form.tsx#L238), [expense-payment-fields.tsx:140](../../../../resources/js/features/expenses/components/expense-payment-fields.tsx#L140), [invoice-form.tsx:487](../../../../resources/js/features/invoices/components/invoice-form.tsx#L487), [Index.tsx:44](../../../../resources/js/pages/ExchangeRates/Index.tsx#L44), [document-details.tsx:86](../../../../resources/js/features/documents/components/document-details.tsx#L86)

## Formula and rounding

Estimate and expense editors show only positive defaults. Invoice editors use the [blank and zero check](UI-209-invoice-rate-emptiness.md). The rate list shows up to six decimals per currency unit. Document details use up to three. Manual rate submission normalizes the string with empty fallback.

## Expected calculation and worked example

A rate of 24.123456 retains six places in the list and displays 24.123 in details.

## Edge cases

Check a zero default and a blank manually entered rate.

## Tests

Related workflow: [exchange-rates.spec.ts](../../../../tests/e2e/tests/exchange-rates.spec.ts). Coverage of the exact example and boundary above has not been established.
