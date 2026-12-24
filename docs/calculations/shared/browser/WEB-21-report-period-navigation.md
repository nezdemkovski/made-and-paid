# WEB-21 · Report period navigation

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Open the report corresponding to the selected period.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[list-filter-bar.tsx:79](../../../../resources/js/features/lists/components/list-filter-bar.tsx#L79), [buckets.ts:4](../../../../resources/js/features/reports/lib/buckets.ts#L4), [Index.tsx:61](../../../../resources/js/pages/Expenses/Index.tsx#L61), [Index.tsx:42](../../../../resources/js/pages/Reports/Index.tsx#L42), [Period.tsx:57](../../../../resources/js/pages/Reports/Period.tsx#L57)

## Formula and rounding

Derive quarter as floor((start month − 1) / 3) + 1. Decode YYYY-Qn, YYYY-MM or year for report drilldown. Only link supported years. Include the selected year in sorted choices and cap the displayed quarter at four.

## Expected calculation and worked example

A period starting in May 2026 belongs to quarter 2. The key 2026-Q2 opens that quarter.

## Edge cases

Check a year outside the supported list.

## Tests

Related workflow: [reports.spec.ts](../../../../tests/e2e/tests/reports.spec.ts). Coverage of the exact example and boundary above has not been established.
