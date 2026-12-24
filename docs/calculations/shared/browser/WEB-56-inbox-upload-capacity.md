# WEB-56 · Inbox upload capacity

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Use remaining slots for files within the allowed size.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Show.tsx:72](../../../../resources/js/pages/Inbox/Show.tsx#L72), [inbox-attach-dialog.tsx:36](../../../../resources/js/features/expenses/components/inbox-attach-dialog.tsx#L36)

## Formula and rounding

Filter incoming files by each server-supplied byte limit then take the first remaining slot count. Warn about the first oversized file. Show the attached date from the first ten timestamp characters.

## Expected calculation and worked example

With two slots and a 100-byte limit, file sizes 120, 70, 80 and 90 select 70 and 80 and warn about 120.

## Edge cases

Check zero remaining slots with an otherwise valid file.

## Tests

Related workflow: [inbox.spec.ts](../../../../tests/e2e/tests/inbox.spec.ts). Coverage of the exact example and boundary above has not been established.
