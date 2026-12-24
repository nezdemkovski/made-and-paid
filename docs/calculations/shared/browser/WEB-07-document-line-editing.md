# WEB-07 · Document line editing

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep line positions and stock selections consistent.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[lines-editor.tsx:96](../../../../resources/js/features/invoices/components/lines-editor.tsx#L96), [lines-editor.tsx:198](../../../../resources/js/features/invoices/components/lines-editor.tsx#L198), [lines-editor.tsx:287](../../../../resources/js/features/invoices/components/lines-editor.tsx#L287), [lines-editor.tsx:347](../../../../resources/js/features/invoices/components/lines-editor.tsx#L347), [discount.ts:9](../../../../resources/js/features/invoices/lib/discount.ts#L9)

## Formula and rounding

Group line errors by numeric index and expose line i as i + 1. Inventory selection replaces a trailing blank-name, zero-price line or appends a row. A nonpayer gets zero VAT. The editor normalizes the percentage. The discount request copies the name, quantity, unit name, unit price and VAT rate from each input line.

## Expected calculation and worked example

An error on line index 2 is shown for line 3. Selecting stock replaces a final unnamed zero-price row.

## Edge cases

Check a blank-name row with a nonzero price.

## Tests

Related workflow: [invoices.spec.ts](../../../../tests/e2e/tests/invoices.spec.ts). Coverage of the exact example and boundary above has not been established.
