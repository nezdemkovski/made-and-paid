# WEB-33 · Narrow chart labels

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Avoid crowding labels on smaller charts.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[income-chart.tsx:80](../../../../resources/js/components/common/income-chart.tsx#L80), [income-chart.tsx:100](../../../../resources/js/components/common/income-chart.tsx#L100), [income-chart.tsx:264](../../../../resources/js/components/common/income-chart.tsx#L264)

## Formula and rounding

Narrow mode needs width below 500 px, over seven points and fixed height or at least 160 px available. Space labels by ceil(24 or 40 px / slot), aligned to the selection. Rotate narrow labels −40°. Tick spacing uses 18 px per interval.

## Expected calculation and worked example

At 480 px wide with eight points and fixed height, narrow mode rotates labels −40°. A 12 px slot shows every second label.

## Edge cases

Check exactly 500 px width and seven points.

## Tests

Related workflow: [responsive.spec.ts](../../../../tests/e2e/tests/responsive.spec.ts). Coverage of the exact example and boundary above has not been established.
