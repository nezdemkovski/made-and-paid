# WEB-26 · Reminder and sending controls

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Offer valid time slots and nonnegative reminder offsets.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[email-automation-fields.tsx:115](../../../../resources/js/features/email/components/email-automation-fields.tsx#L115), [email-automation-fields.tsx:128](../../../../resources/js/features/email/components/email-automation-fields.tsx#L128), [email-automation-fields.tsx:222](../../../../resources/js/features/email/components/email-automation-fields.tsx#L222), [Show.tsx:73](../../../../resources/js/pages/EmailSettings/Show.tsx#L73)

## Formula and rounding

Remove the last sending-time option from start and first from end. Strip one leading zero on display. Reminder day controls have minimum zero and coerce empty or invalid numbers to zero.

## Expected calculation and worked example

A blank reminder offset becomes 0, and a displayed time of 08:30 becomes 8:30.

## Edge cases

Check the earliest end and latest start options.

## Tests

Related workflow: [email-automation.spec.ts](../../../../tests/e2e/tests/email-automation.spec.ts). Coverage of the exact example and boundary above has not been established.
