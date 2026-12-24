# WEB-18 · Calendar date input

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Accept common date formats and reject invalid calendar days.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[date-input.tsx:19](../../../../resources/js/components/common/date-input.tsx#L19), [format.ts:113](../../../../resources/js/lib/format.ts#L113)

## Formula and rounding

Accept YYYY-M-D or D.M.YYYY with optional spaces after dots. Empty clears the field. Reject missing or zero parts and normalized month rollover. Construct a local calendar date and pad month and day to two digits. Display day.month.year.

## Expected calculation and worked example

“3. 2. 2026” normalizes to 2026-02-03.

## Edge cases

Enter 29 February in a non-leap year.

## Tests

Related workflow: [payment-dates.spec.ts](../../../../tests/e2e/tests/payment-dates.spec.ts). Coverage of the exact example and boundary above has not been established.
