# WEB-32 · Income bar dimensions

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Fit bars and the unpaid portion within each chart slot.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[income-chart.tsx:98](../../../../resources/js/components/common/income-chart.tsx#L98), [income-chart.tsx:105](../../../../resources/js/components/common/income-chart.tsx#L105), [income-chart.tsx:250](../../../../resources/js/components/common/income-chart.tsx#L250)

## Formula and rounding

Income plot left margin is at least 44 px or eight per tick character plus ten. Divide available width by point count, guarding zero. Bar width is 29% of a slot with expenses or 48% otherwise, capped at 48 px. Unpaid overlay extends between income and income minus unpaid.

## Expected calculation and worked example

With a 100 px slot and nonzero expenses, the bar is 29 px wide. Income 80 and unpaid 30 span values 50–80.

## Edge cases

Check a very wide slot against the 48 px cap.

## Tests

Related workflow: [dashboard.spec.ts](../../../../tests/e2e/tests/dashboard.spec.ts). Coverage of the exact example and boundary above has not been established.
