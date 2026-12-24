# WEB-22 · Year steps and row numbers

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep report navigation within the available years.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[report-toolbar.tsx:19](../../../../resources/js/features/reports/components/report-toolbar.tsx#L19), [subject-detail.tsx:66](../../../../resources/js/features/subjects/components/subject-detail.tsx#L66), [Goals.tsx:81](../../../../resources/js/pages/Reports/Goals.tsx#L81), [ranking-table.tsx:23](../../../../resources/js/features/reports/components/ranking-table.tsx#L23), [Index.tsx:65](../../../../resources/js/pages/ContactOverview/Index.tsx#L65)

## Formula and rounding

Step report and contact years by ±1 within supplied bounds. Accept only a changed integer in range. Goal rows use the supplied month or index + 1. Ranking positions start at one.

## Expected calculation and worked example

From 2025 with bounds 2024–2026, advancing one year selects 2026.

## Edge cases

Try another forward step at the upper bound.

## Tests

Related workflow: [reports.spec.ts](../../../../tests/e2e/tests/reports.spec.ts). Coverage of the exact example and boundary above has not been established.
