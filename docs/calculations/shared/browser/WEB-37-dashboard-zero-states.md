# WEB-37 · Dashboard zero states

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Show the correct empty and overdue states.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Exact decimal predicates](../../../../resources/js/lib/amount.ts) · [panels.ts:27](../../../../resources/js/features/dashboard/lib/panels.ts#L27), [cashflow-panel.tsx:23](../../../../resources/js/features/dashboard/components/cashflow-panel.tsx#L23), [chart-panel.tsx:95](../../../../resources/js/features/dashboard/components/chart-panel.tsx#L95), [chart-panel.tsx:111](../../../../resources/js/features/dashboard/components/chart-panel.tsx#L111)

## Formula and rounding

Dashboard negative styling excludes signed zero. Show overdue cash flow if either direction is nonzero. Default a missing selected bucket to the last. A chart is empty if all income, expense and profit values are zero, also testing unpaid in the unpaid variant.

## Expected calculation and worked example

An unpaid chart with zero income, expenses and profit but unpaid 30 is not empty.

## Edge cases

Check signed zero in an overdue bucket.

## Tests

Related workflow: [dashboard.spec.ts](../../../../tests/e2e/tests/dashboard.spec.ts). Coverage of the exact example and boundary above has not been established.
