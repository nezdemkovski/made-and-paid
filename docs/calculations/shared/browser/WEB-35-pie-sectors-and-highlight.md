# WEB-35 · Pie sectors and highlight

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Represent the positive share of each category.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Exact decimal predicates](../../../../resources/js/lib/amount.ts) · [pie-chart.tsx:20](../../../../resources/js/features/reports/components/pie-chart.tsx#L20), [pie-chart.tsx:90](../../../../resources/js/features/reports/components/pie-chart.tsx#L90), [tag-sums.tsx:40](../../../../resources/js/features/reports/components/tag-sums.tsx#L40), [Tags.tsx:109](../../../../resources/js/pages/Reports/Tags.tsx#L109)

## Formula and rounding

Extend [UI-03](../display/UI-03-category-sector-angles.md). Start at −π/2. Advance by 2π × positive share and use the large arc above π. Highlight adds 5 px. Tooltip uses supplied share to one decimal. Tag rows keep nonzero values in scope and zero out the other series.

## Expected calculation and worked example

Values 3 and 1 give sectors of 270° and 90°. The first uses the large arc.

## Edge cases

Check a share of exactly half and a negative category.

## Tests

Related workflow: [reports.spec.ts](../../../../tests/e2e/tests/reports.spec.ts). Coverage of the exact example and boundary above has not been established.
