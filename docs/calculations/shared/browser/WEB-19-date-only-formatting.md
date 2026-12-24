# WEB-19 · Date-only formatting

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep calendar dates stable across browser time zones.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[format.ts:77](../../../../resources/js/lib/format.ts#L77), [format.ts:162](../../../../resources/js/lib/format.ts#L162), [calendar.tsx:41](../../../../resources/js/components/ui/calendar.tsx#L41), [cashflow-panel.tsx:38](../../../../resources/js/features/dashboard/components/cashflow-panel.tsx#L38)

## Formula and rounding

Format the first ten date characters in UTC. Short dates use two-digit components. Add days by UTC calendar rollover. Localize month names using the first day of a reference year in UTC. Cash-flow ranges also use UTC. Calendar buttons use locale dates.

## Expected calculation and worked example

Adding one UTC calendar day to 2026-12-31 yields 2027-01-01.

## Edge cases

Display a date-only value in a time zone west of UTC.

## Tests

Related workflow: [company-clock.spec.ts](../../../../tests/e2e/tests/company-clock.spec.ts). Coverage of the exact example and boundary above has not been established.
