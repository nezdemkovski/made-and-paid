# WEB-60 · Deal stage progress

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show the current position in the sales pipeline.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[deal-flow-form.tsx:55](../../../../resources/js/features/deals/components/deal-flow-form.tsx#L55), [deal-flow-form.tsx:113](../../../../resources/js/features/deals/components/deal-flow-form.tsx#L113), [deal-stage-tracker.tsx:20](../../../../resources/js/features/deals/components/deal-stage-tracker.tsx#L20), [deal-next-step.tsx:192](../../../../resources/js/features/deals/components/deal-next-step.tsx#L192)

## Formula and rounding

Number stages from one for visible and accessible labels. New stage keys increment from the initial count. Earlier indices are past, matching is current, later are future. Completed steps have a completion date.

## Expected calculation and worked example

For three stages with current index 1, stage 1 is past, stage 2 current and stage 3 future.

## Edge cases

Add a stage after removing an earlier one and check key uniqueness.

## Tests

Related scenarios: [test](../../../../tests/e2e/tests/deals.spec.ts#L38).
