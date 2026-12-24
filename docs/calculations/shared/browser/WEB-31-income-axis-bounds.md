# WEB-31 · Income axis bounds

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Fit positive and negative values on one readable axis.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Tag chart values](../../../../resources/js/pages/Reports/Tags.tsx) · [Contact chart values](../../../../resources/js/features/subjects/components/subject-detail.tsx) · [income-chart.tsx:80](../../../../resources/js/components/common/income-chart.tsx#L80), [income-chart.tsx:90](../../../../resources/js/components/common/income-chart.tsx#L90)

## Formula and rounding

Extend [UI-04](../display/UI-04-readable-axis-steps.md). Use income, expenses and optionally profit, including zero in the range. Step = nice range / 4 with a 200,000 fallback range. Round the lower bound down to a step and the upper up, spanning at least four steps. Tick count = round(span / step) + 1.

## Expected calculation and worked example

For minimum −20 and maximum 80, the range is 100, step 25, bounds −25 and 100, with six ticks.

## Edge cases

Try an all-zero data set and check the fallback range.

## Tests

Related workflow: [dashboard.spec.ts](../../../../tests/e2e/tests/dashboard.spec.ts). Coverage of the exact example and boundary above has not been established.
