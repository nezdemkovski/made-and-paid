# SUP-08 · Print foreground color

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Choose readable text for an invoice’s brand color.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[page.go](../../../../support/documents/page.go#L428)

## Formula and rounding

For print text color divide each RGB byte by 255. Linearize s ≤ 0.03928 as s / 12.92, otherwise ((s + 0.055) / 1.055)^2.4. Choose #1f1f1f above weighted luminance 0.45 using weights 0.2126, 0.7152, 0.0722 and white otherwise. Invalid input returns white.

## Expected calculation and worked example

A white background gives luminance 1 and selects #1f1f1f. Black gives 0 and selects white.

## Edge cases

Check that malformed color input falls back to white.

## Tests

Related scenarios: [test](../../../../support/documents/page_test.go#L184).
