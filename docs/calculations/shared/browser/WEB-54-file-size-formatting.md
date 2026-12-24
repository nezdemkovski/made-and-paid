# WEB-54 · File size formatting

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Display byte counts in a compact unit.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[format.ts:203](../../../../resources/js/lib/format.ts#L203), [public-attachments.tsx:25](../../../../resources/js/features/files/components/public-attachments.tsx#L25), [Index.tsx:181](../../../../resources/js/pages/Exports/Index.tsx#L181)

## Formula and rounding

Display raw bytes below 1,024. Divide by 1,024 and round to zero decimals below 1 MiB. Otherwise divide by 1,048,576 and show up to one decimal. Labels use kB and MB.

## Expected calculation and worked example

1,536 bytes divided by 1,024 gives 1.5, displayed as 2 kB after rounding.

## Edge cases

Check exactly 1,048,576 bytes for the MB transition.

## Tests

Related workflow: [attachments.spec.ts](../../../../tests/e2e/tests/attachments.spec.ts). Coverage of the exact example and boundary above has not been established.
