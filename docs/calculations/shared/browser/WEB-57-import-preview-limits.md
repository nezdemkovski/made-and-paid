# WEB-57 · Import preview limits

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep file mapping and error previews readable.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[statement-import.tsx:49](../../../../resources/js/features/bank/components/statement-import.tsx#L49), [statement-import.tsx:206](../../../../resources/js/features/bank/components/statement-import.tsx#L206), [statement-import.tsx:231](../../../../resources/js/features/bank/components/statement-import.tsx#L231), [Create.tsx:62](../../../../resources/js/pages/ContactImports/Create.tsx#L62), [Create.tsx:209](../../../../resources/js/pages/InventoryImports/Create.tsx#L209)

## Formula and rounding

Skip null import mappings, coerce selected column indices to numbers, number unnamed headings from one and show the first five statement rows. Limit contact and stock import errors to 50.

## Expected calculation and worked example

Eight statement rows show five in preview and 65 stock errors show the first 50.

## Edge cases

Check an unnamed first column and a null mapping.

## Tests

Related workflow: [pairing.spec.ts](../../../../tests/e2e/tests/pairing.spec.ts). Coverage of the exact example and boundary above has not been established.
