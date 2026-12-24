# WEB-83 · Client identifiers and QR freshness

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep generated request identifiers well formed and show only current QR output.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[random-uuid.ts:2](../../../../resources/js/lib/random-uuid.ts#L2), [use-qr-svg.ts:8](../../../../resources/js/lib/use-qr-svg.ts#L8)

## Formula and rounding

Generate 16 random bytes, set version 4 and variant bits, then format hexadecimal groups 8-4-4-4-12. QR rendering delegates to the QR library with zero margin and accepts only output matching the latest text.

## Expected calculation and worked example

Sixteen bytes yield 32 hex digits in groups of 8, 4, 4, 4 and 12 with four separators, for 36 characters.

## Edge cases

Complete a QR request after a newer text value has been entered.

## Tests

Related workflow: [web-invoice.spec.ts](../../../../tests/e2e/tests/web-invoice.spec.ts). Coverage of the exact example and boundary above has not been established.
