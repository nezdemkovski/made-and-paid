# DOC-46 · Payment account currency eligibility

[Register](../../README.md) · [Shared / payments](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Choose which bank or cash account can supply the movement amount.

## Legal basis

This is an application rule for recording or validating amounts. It does not determine the legal effect of a payment.

## Current implementation

[payment_accounts.go:39](../../../../actions/payment_accounts.go#L39), [payment_accounts.go:63](../../../../actions/payment_accounts.go#L63), [payment_accounts.go:103](../../../../actions/payment_accounts.go#L103), [invoice_payments.go:257](../../../../actions/invoice_payments.go#L257), [expense_payments.go:145](../../../../actions/expense_payments.go#L145)

## Formula and rounding

The picker includes active same-currency accounts, the designated account and, when requested, active domestic banks. At booking, a different currency requires either the designated account or an active local-currency bank for an expense. For a matching currency, `paymentAmountsOf` does not independently require the selected account to be active. The invoice defaults to its own account. For an expense the designated account is the first active account. A foreign bank amount must pass the separate [amount checks](DOC-29-bank-movement-amount.md).

## Expected calculation and worked example

A EUR 40 expense can debit a non-default active CZK bank for CZK 1,001. A EUR invoice cannot use that CZK account unless it is its designated account.

## Edge cases

Check a deactivated designated account. The booking comparison permits it. The picker’s active filter applies to ordinary alternatives.

## Tests

Related scenarios include [expense_payments_test.go:112](../../../../tests/feature/expense_payments_test.go#L112), [expense_payments_test.go:160](../../../../tests/feature/expense_payments_test.go#L160), [invoice_payments_test.go:227](../../../../tests/feature/invoice_payments_test.go#L227).
