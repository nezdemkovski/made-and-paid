# WEB-36 · Report change indicators

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Distinguish missing comparisons from unchanged performance.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[yoy.tsx:9](../../../../resources/js/features/reports/components/yoy.tsx#L9), [goals-editor.tsx:30](../../../../resources/js/features/reports/components/goals-editor.tsx#L30), [Goals.tsx:53](../../../../resources/js/pages/Reports/Goals.tsx#L53)

## Formula and rounding

Year-over-year null displays a dash, numeric zero has no arrow and nonzero sign determines direction. Inversion reverses favorable styling. Show year-over-year values to one decimal and goal fulfilment to whole percent. Blank zero goal amounts in the editor and use [UI-02](../display/UI-02-goal-percentage-input.md) for percentage inputs.

## Expected calculation and worked example

A missing comparison shows a dash. A change of 2.34% displays an upward indicator and 2.3%.

## Edge cases

Check zero change with inverted favorable styling.

## Tests

Related workflow: [report-figures.spec.ts](../../../../tests/e2e/tests/report-figures.spec.ts). Coverage of the exact example and boundary above has not been established.
