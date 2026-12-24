# DOC-47 · Expense payment quote inputs

[Register](../../README.md) · [Shared / payments](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Estimate the local value of the proposed payment before booking it.

## Legal basis

This is an application rule for recording or validating amounts. It does not determine the legal effect of a payment.

## Current implementation

[expense_payments.go:31](../../../../actions/expense_payments.go#L31), [payment_accounts.go:145](../../../../actions/payment_accounts.go#L145)

## Formula and rounding

Echo the expense ID, entered date and amount. Omit the local quote for missing dates, missing or zero amounts and expenses already in local currency. Otherwise send the entered amount through the [local conversion](DOC-30-local-value-of-a-payment.md), with the expense rate as the fallback when allowed. The quote does not reserve funds.

## Expected calculation and worked example

For a EUR 100 expense with a stored rate of 24 and a current fixed rate of 24.51, a proposed EUR 40 payment gives 40 × 24.51 = CZK 980.40.

## Edge cases

Removing the date clears the local result. Check that the browser ignores a response for an earlier amount.

## Tests

Related scenarios include [expense_payments_test.go:183](../../../../tests/feature/expense_payments_test.go#L183).
