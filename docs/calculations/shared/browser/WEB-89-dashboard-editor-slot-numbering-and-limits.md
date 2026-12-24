# WEB-89 · Dashboard editor slot numbering and limits

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep new widget identifiers distinct when editing a saved layout or resetting it to defaults.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[slotsOf](../../../../resources/js/features/dashboard/lib/grid.ts#L87), [slotCounter](../../../../resources/js/features/dashboard/components/layout-editor.tsx#L214), [addWidget](../../../../resources/js/features/dashboard/components/layout-editor.tsx#L336), [removeLimit](../../../../resources/js/features/dashboard/components/layout-editor.tsx#L184), [addLimit](../../../../resources/js/features/dashboard/components/layout-editor.tsx#L298)

## Formula and rounding

Initial slot IDs are zero-based array indices. Start the new ID counter at the larger of the default and saved widget counts. Assign the current ID and increment by one on each addition. Disable removal at one slot and disable adding when slot count reaches available choice count or the form is processing.

## Expected calculation and worked example

With 6 defaults and 4 saved widgets, the first added ID is 6. Removing that widget and adding another during the same edit gives ID 7.

## Edge cases

Restoring defaults rebuilds IDs from zero without resetting the addition counter.

## Tests

Related scenarios in [dashboard](../../../../tests/e2e/tests/dashboard.spec.ts#L360). Exact boundary coverage has not been established.
