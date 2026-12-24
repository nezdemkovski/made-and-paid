# WEB-76 · Printed title thresholds

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Shrink long template headings according to UTF-8 byte length.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[atlas.html:62](../../../../resources/views/documents/themes/atlas.html#L62), [brief.html:42](../../../../resources/views/documents/themes/brief.html#L42), [maison.html:63](../../../../resources/views/documents/themes/maison.html#L63), [studio.html:48](../../../../resources/views/documents/themes/studio.html#L48), [ledger.html:28](../../../../resources/views/documents/themes/ledger.html#L28)

## Formula and rounding

Go template string length counts UTF-8 bytes. Above 11 bytes, Atlas changes 62 to 36 px, Brief 58 to 36, Maison 72 to 40 and Studio 76 to 38. Ledger changes 88 to 48 above 12.

## Expected calculation and worked example

A 12-byte ASCII title uses 36 px in Atlas while Ledger still uses 88 px.

## Edge cases

Check six two-byte letters against the 11-byte boundary.

## Tests

Related workflow: [printouts.spec.ts](../../../../tests/e2e/tests/printouts.spec.ts). Coverage of the exact example and boundary above has not been established.
