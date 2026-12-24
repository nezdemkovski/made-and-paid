# WEB-84 · Automatic rate date

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Refresh foreign exchange quotes without overwriting manual input.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[document-form.ts:30](../../../../resources/js/lib/document-form.ts#L30), [document-form.ts:40](../../../../resources/js/lib/document-form.ts#L40), [document-form.ts:60](../../../../resources/js/lib/document-form.ts#L60)

## Formula and rounding

For a foreign document, prefer an explicit rate date, then taxable supply date, then issue date. Replace only blank, zero or previously automatic rates. Clear stale automatic values and ignore superseded replies.

## Expected calculation and worked example

With taxable date 5 May, issue date 8 May and no explicit date, request 5 May for an empty rate.

## Edge cases

Type a manual rate before the automatic response arrives.

## Tests

[Saved rate windows](../../../../tests/e2e/tests/invoice-vat-evidence.spec.ts) · [Automatic and edited rates](../../../../tests/e2e/tests/exchange-rates.spec.ts)
