# DOC-17 · Self-assessed expense VAT

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Track self-assessed tax separately from supplier debt.

## Legal basis

**Scope** Czech transactions, December 2026

For an eligible domestic reverse-charge purchase, [VAT Act § 92a(1, 5)](https://www.zakonyprolidi.cz/cs/2004-235#p92a) makes the recipient responsible for calculating and recording VAT. Applying [§ 37(a)](https://www.zakonyprolidi.cz/cs/2004-235#p37) to CZK 100 at 21% yields 21 in tax records while the supplier receives 100. This covers the net supplier debt and separately calculated tax only. Eligibility, deduction rights and subsequent settlement remain separate.

## Current implementation

[buildExpense](../../../../actions/expenses.go#L145), [totalsOf](../../../../support/documents/totals.go#L72)

## Formula and rounding

Self-assessed expenses force tax-exclusive prices. Store VAT separately and set both total and payable to the base. Return before copying the rounding adjustment and advances.

## Expected calculation and worked example

A 100.00 net expense at 21% records VAT of 21.00 and a supplier debt of 100.00.

## Edge cases

Check that whole-unit rounding does not replace the self-assessed expense base.

## Tests

[Scenario review](../../combination-audit.md#currency-invoice-classification-and-payment-codes) · 24 December 2026

Related workflow: [vat_statements_test.go](../../../../tests/feature/vat_statements_test.go). Coverage of the exact example and boundary above has not been established.
