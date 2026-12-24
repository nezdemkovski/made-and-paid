# WEB-77 · Noir heading and spacing

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep Noir titles within the available width.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[noir.html:52](../../../../resources/views/documents/themes/noir.html#L52), [noir.html:89](../../../../resources/views/documents/themes/noir.html#L89)

## Formula and rounding

Noir clamps 938 px divided by title byte length to 42–134 px. Add spacing for at most three rows only without a VAT table or condensed lines.

## Expected calculation and worked example

A 14-byte title gives 938 / 14 = 67 px. A four-byte title reaches the 134 px cap.

## Edge cases

Check a 23-byte title and four document rows.

## Tests

Related workflow: [printouts.spec.ts](../../../../tests/e2e/tests/printouts.spec.ts). Coverage of the exact example and boundary above has not been established.
