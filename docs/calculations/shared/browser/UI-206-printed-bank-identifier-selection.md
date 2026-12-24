# UI-206 · Printed bank identifier selection

[Register](../../README.md) · [Browser and templates](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 at `8e85d69`

## Purpose

Choose which bank details are available to printed document layouts.

## Legal basis

The application chooses which stored identifiers to present. The separate [payment QR rule](../documents/DOC-42-payment-qr-amount.md) covers encoding.

## Current implementation

[Eligibility](../../../../support/documents/page.go#L156) · [Payment fields](../../../../support/documents/page.go#L180) · [Raw account fallback](../../../../support/documents/page.go#L210)

## Formula and rounding

Expose bank details only for a bank payment with a visible account on a document other than an estimate. Include a stored domestic number when present. Include available IBAN and SWIFT values when visibility is set to always, currencies differ, or the domestic number is absent. The raw account value prefers the domestic number and falls back to IBAN.

## Expected calculation and worked example

With a local currency of CZK, a EUR bank invoice in automatic mode can show the domestic number, IBAN and SWIFT together. The raw account value remains the domestic number.

## Edge cases

A local invoice with no domestic number can still show IBAN. Missing field values are filtered out. Turning off the QR image leaves account visibility unchanged.

## Tests

[TestPrintedPaymentInstructions](../../../../support/documents/page_test.go#L28) checks automatic visibility, forced visibility, missing domestic numbers, hidden details, cash, estimates and the independent QR toggle.
