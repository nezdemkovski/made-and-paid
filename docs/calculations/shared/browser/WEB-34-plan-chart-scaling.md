# WEB-34 · Plan chart scaling

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Compare actual and planned values around zero.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Original decimal amounts](../../../../resources/js/pages/Reports/Goals.tsx) · [plan-chart.tsx:12](../../../../resources/js/features/reports/components/plan-chart.tsx#L12), [plan-chart.tsx:37](../../../../resources/js/features/reports/components/plan-chart.tsx#L37), [Goals.tsx:81](../../../../resources/js/pages/Reports/Goals.tsx#L81)

## Formula and rounding

Let v be the largest absolute actual or plan amount. For v > 0, multiply 4 × 10^floor(log10(v)) by the first of 0.25, 0.5, 1, 2, 2.5, 5 or 10 that gives a bound at least v. Use 100,000 when v is zero. Mirror negative ranges about zero if needed. Use five ticks, bar width min(30 px, 30% of slot) and absolute pixel distance from zero for height.

Only the geometry uses floating-point coordinates. Tooltip values use the exact original decimal strings, including for large amounts.

## Expected calculation and worked example

With plan 100 and actual −40 the five ticks are −100, −50, 0, 50 and 100.

## Edge cases

Check all-zero inputs and the 30 px bar cap.

## Tests

Related workflow: [reports.spec.ts](../../../../tests/e2e/tests/reports.spec.ts). Coverage of the exact example and boundary above has not been established.
