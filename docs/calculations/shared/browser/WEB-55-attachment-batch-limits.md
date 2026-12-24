# WEB-55 · Attachment batch limits

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Prevent excessive attachment count or combined size.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[attachments-field.tsx:15](../../../../resources/js/features/files/components/attachments-field.tsx#L15), [attachments-field.tsx:43](../../../../resources/js/features/files/components/attachments-field.tsx#L43)

## Formula and rounding

Reject a batch when existing plus selected files exceed five or their combined sizes exceed 25 × 1,024² bytes. Equal limits pass.

## Expected calculation and worked example

Three existing files totaling 20 MiB and two new ones totaling 5 MiB meet both limits exactly.

## Edge cases

Add one byte while keeping the file count at five.

## Tests

Related scenarios: [test](../../../../tests/e2e/tests/attachments.spec.ts#L42).
