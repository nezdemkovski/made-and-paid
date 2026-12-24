# WEB-21 · Report period navigation

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Open the report corresponding to the selected period.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[list-filter-bar.tsx:79](../../../../resources/js/features/lists/components/list-filter-bar.tsx#L79), [buckets.ts:4](../../../../resources/js/features/reports/lib/buckets.ts#L4), [Index.tsx:61](../../../../resources/js/pages/Expenses/Index.tsx#L61), [Index.tsx:42](../../../../resources/js/pages/Reports/Index.tsx#L42), [Period.tsx:57](../../../../resources/js/pages/Reports/Period.tsx#L57)

## Formula and rounding

Display the selected-year headline independently of the complete table footer using [REP-10](../reports/REP-10-rounded-report-rows-and-totals.md). Derive quarter as floor((start month − 1) / 3) + 1. Decode YYYY-Qn, YYYY-MM or year for report drilldown. Only link supported years. Include the selected year in sorted choices and cap the displayed quarter at four.

## Expected calculation and worked example

A period starting in May 2026 belongs to quarter 2. The key 2026-Q2 opens that quarter.

## Edge cases

Check a year outside the supported list.

## Tests

[Quarterly and annual views preserve the selected year in the headline](../../../../tests/feature/reports_test.go#L212).

[Quarterly browser check](../../../../tests/e2e/tests/reports.spec.ts#L70) shows 5,500.00 in the headline and 6,500.00 in the footer. [Older quarter drilldown](../../../../tests/e2e/tests/reports.spec.ts#L117) preserves the reporting basis.
