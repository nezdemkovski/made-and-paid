# UI-211 · Invoice due countdown

[Register](../../README.md) · [Browser and templates](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Decide whether an invoice needs a due-date hint.

## Legal basis

This is a display rule.

## Current implementation

[Calendar days](../../../../models/invoice.go#L284) · [List hint](../../../../resources/js/features/invoices/components/invoice-row.tsx#L220) · [Invoice summary](../../../../resources/js/pages/Invoices/Show.tsx#L215)

## Formula and rounding

The server supplies the signed number of calendar days from company today to the due date for unpaid invoices. The detail page shows a countdown for a positive value and a due-today hint for zero.

## Expected calculation and worked example

On 1 March, an unpaid invoice due on 15 March has a countdown of 14 days. On 15 March the label changes to due today.

## Edge cases

A negative count suppresses this hint. A paid invoice receives null. Drafts have no detail summary.

## Tests

[Invoice details](../../../../tests/e2e/tests/invoices.spec.ts#L45) check a 14-day countdown. [Invoice list](../../../../tests/e2e/tests/invoice-list.spec.ts#L49) covers the related list display.
