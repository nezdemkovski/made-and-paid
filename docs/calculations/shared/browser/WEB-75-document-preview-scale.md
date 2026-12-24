# WEB-75 · Document preview scale

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Fit paper on screen while supporting bounded zoom.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[invoice-preview.tsx:78](../../../../resources/js/features/appearance/components/invoice-preview.tsx#L78), [invoice-preview.tsx:134](../../../../resources/js/features/appearance/components/invoice-preview.tsx#L134), [invoice-preview.tsx:199](../../../../resources/js/features/appearance/components/invoice-preview.tsx#L199), [document-frame.tsx:11](../../../../resources/js/features/printouts/components/document-frame.tsx#L11)

## Formula and rounding

Preview paper starts at 794 × 1,123 px and grows to body scroll height. Fit is the minimum width ratio, height ratio and one, ignoring height in unexpanded panels below 280 px. Zoom by 0.2 between fit and 1.6. Round percent to an integer. Public document frames use at least 900 px.

## Expected calculation and worked example

With 397 px available width and sufficient height, a 794 px sheet fits at 50%. One zoom step reaches 70%.

## Edge cases

Check a collapsed panel below 280 px high.

## Tests

Related workflow: [appearance.spec.ts](../../../../tests/e2e/tests/appearance.spec.ts). Coverage of the exact example and boundary above has not been established.
