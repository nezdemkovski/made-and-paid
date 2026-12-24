# WEB-67 · Name and color limits

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Bound text used for names, tags and branding.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Company.tsx:139](../../../../resources/js/pages/Settings/Company.tsx#L139), [deal-flow-form.tsx:91](../../../../resources/js/features/deals/components/deal-flow-form.tsx#L91), [deal-flow-form.tsx:115](../../../../resources/js/features/deals/components/deal-flow-form.tsx#L115), [Index.tsx:183](../../../../resources/js/pages/Tags/Index.tsx#L183), [Show.tsx:323](../../../../resources/js/pages/Appearance/Show.tsx#L323)

## Formula and rounding

Company, flow and stage names cap at 255 characters. Tag name caps at 50 and appearance color text at seven. These are form constraints.

## Expected calculation and worked example

A tag of 50 ASCII letters fits, while 51 exceeds the field limit.

## Edge cases

Check a seven-character hex color including its leading hash.

## Tests

Related workflow: [appearance.spec.ts](../../../../tests/e2e/tests/appearance.spec.ts). Coverage of the exact example and boundary above has not been established.
