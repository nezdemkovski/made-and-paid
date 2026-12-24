# WEB-10 · Deal amount and rate

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep deal currency and entered value consistent.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[deal-values.ts:27](../../../../resources/js/features/deals/lib/deal-values.ts#L27), [deal-values.ts:38](../../../../resources/js/features/deals/lib/deal-values.ts#L38)

## Formula and rounding

A blank deal amount becomes null. Preserve stored decimals while editing. Local currency forces rate 1, otherwise normalize the entered rate.

## Expected calculation and worked example

A local-currency deal with a blank value submits null for amount and 1 for rate.

## Edge cases

Switch from a foreign deal with an existing rate to local currency.

## Tests

Related workflow: [deals.spec.ts](../../../../tests/e2e/tests/deals.spec.ts). Coverage of the exact example and boundary above has not been established.
