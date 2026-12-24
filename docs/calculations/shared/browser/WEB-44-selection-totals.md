# WEB-44 · Selection totals

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Display totals only for the current visible selection.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[use-bulk-selection.ts:18](../../../../resources/js/features/bulk/lib/use-bulk-selection.ts#L18), [use-bulk-selection.ts:73](../../../../resources/js/features/bulk/lib/use-bulk-selection.ts#L73), [bulk-bar.tsx:153](../../../../resources/js/features/bulk/components/bulk-bar.tsx#L153), [Index.tsx:145](../../../../resources/js/pages/Invoices/Index.tsx#L145), [Index.tsx:188](../../../../resources/js/pages/Expenses/Index.tsx#L188)

## Formula and rounding

Intersect selected IDs with visible IDs. Compare selection size with page length. Debounce totals by 150 ms, ignore mismatched server counts and show the result only when the stored Set and current selection are the same object. A new Set containing identical IDs fails this check.

## Expected calculation and worked example

Selected IDs 1, 2 and 3 with visible IDs 2, 3 and 4 leave two selected. Ignore a reply reporting three records.

## Edge cases

Change to another two-item selection while the first request is pending.

## Tests

Related scenarios: [test](../../../../tests/e2e/tests/bulk.spec.ts#L42).
