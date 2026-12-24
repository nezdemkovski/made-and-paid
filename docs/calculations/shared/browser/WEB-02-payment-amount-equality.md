# WEB-02 · Payment amount equality

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Recognize a payment covering the full remainder.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[amount.ts:6](../../../../resources/js/lib/amount.ts#L6), [invoice-payment-dialog.tsx:83](../../../../resources/js/features/invoices/components/invoice-payment-dialog.tsx#L83), [expense-payment-dialog.tsx:78](../../../../resources/js/features/expenses/components/expense-payment-dialog.tsx#L78)

## Formula and rounding

Canonical comparison removes leading integer zeros and trailing fractional zeros but retains the sign, including negative zero. Invalid values canonicalize to empty. Expenses use equality. For invoices, coversAmount rejects empty or opposite-sign inputs. Pad the fractional parts to equal length, then compare the magnitudes by length and lexicographic order. A payment at least as large as the balance defaults to paid. An explicit switch overrides the default.

## Expected calculation and worked example

“0010.00” and “10” match, so the initial paid option is on.

## Edge cases

A payment of −101 against a positive 100 balance cannot settle it. A payment of 101 defaults to paid. The server enforces the direction of the invoice and its outstanding balance.

## Tests

[Partial payment, wrong sign and overpayment](../../../../tests/e2e/tests/company-country.spec.ts) · [test](../../../../tests/e2e/tests/currency-precision.spec.ts#L8).
