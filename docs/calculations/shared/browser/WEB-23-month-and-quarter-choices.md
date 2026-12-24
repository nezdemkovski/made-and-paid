# WEB-23 · Month and quarter choices

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Encode the period selected for an export or report.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Create.tsx:179](../../../../resources/js/pages/Exports/Create.tsx#L179), [Index.tsx:54](../../../../resources/js/pages/InventoryMoves/Index.tsx#L54), [Settings.tsx:160](../../../../resources/js/pages/Taxes/Settings.tsx#L160), [Index.tsx:127](../../../../resources/js/pages/VatStatements/Index.tsx#L127)

## Formula and rounding

Use one-based month choices 1–12 for exports, stock history and fiscal start. Export month keys append m. Group VAT periods as [CZ-02](../../countries/cz/vat/CZ-02-vat-statement-quarter-grouping.md) and offer OSS only for quarters.

## Expected calculation and worked example

Selecting March produces the export month key 3m. Month 3 is the third option.

## Edge cases

Check that monthly VAT periods do not offer OSS.

## Tests

Related workflow: [exports.spec.ts](../../../../tests/e2e/tests/exports.spec.ts). Coverage of the exact example and boundary above has not been established.
