# WEB-90 · Dashboard layout equivalence

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Determine when to enable saving and when to remove a personal layout override.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[same](../../../../resources/js/features/dashboard/components/layout-editor.tsx#L219), [widgetValue](../../../../resources/js/features/dashboard/lib/panels.ts#L6), [save](../../../../resources/js/features/dashboard/components/layout-editor.tsx#L252)

## Formula and rounding

Compare equal-length lists after rebuilding reference slots. At each position compare panel identity, JSON-encoded links and JSON-encoded cell. A chart identity includes its variant, defaulting to issued-on. Differences from the saved list enable saving when idle. Equality with defaults selects deletion of the personal override on save.

## Expected calculation and worked example

With saved order A then B and default order B then A, restoring both default cells and order gives a changed layout equal to defaults. Saving deletes the override.

## Edge cases

Changing only a link’s position can change equality. A chart with no variant uses the same identity as an explicit issued-on chart.

## Tests

Related scenarios in [reorder and restore defaults](../../../../tests/e2e/tests/dashboard.spec.ts#L387). Exact boundary coverage has not been established.
