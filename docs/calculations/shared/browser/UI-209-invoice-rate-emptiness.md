# UI-209 · Invoice rate emptiness

[Register](../../README.md) · [Browser and templates](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 at `8e85d69`

## Purpose

Distinguish a missing exchange rate from a manual rate before filling an invoice editor.

## Legal basis

This is a product rule for the user interface.

## Current implementation

[Exact decimal predicates](../../../../resources/js/lib/amount.ts) · [Text predicate and automatic replacement](../../../../resources/js/lib/document-form.ts#L30) · [Invoice default](../../../../resources/js/features/invoices/components/invoice-form.tsx#L490) · [Estimate default](../../../../resources/js/features/estimates/components/estimate-form.tsx#L238) · [Expense default](../../../../resources/js/features/expenses/components/expense-payment-fields.tsx#L140)

## Formula and rounding

Trim surrounding whitespace. Treat an empty string or one or more zeros optionally followed by a decimal point or comma and zero or more zeros as empty. For a nonempty invoice default use the decimal input formatter. The predicate performs no rounding. See [WEB-84](WEB-84-automatic-rate-date.md) for replacement timing.

## Expected calculation and worked example

The invoice defaults "00,00" and "0." leave the field blank. The value "0.001" is present. A newly returned automatic rate can fill the blank field if the currency still matches.

## Edge cases

The strings "-0" and ".0" fail the textual zero pattern. Estimate and expense defaults instead require a valid positive decimal string. These display checks do not establish that the submitted rate is valid.

## Tests

[Automatic and edited rates](../../../../tests/e2e/tests/exchange-rates.spec.ts) covers the related workflow. The signed and separator-only variants are derived from the predicate.
