# WEB-69 · Text color on custom backgrounds

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Choose readable foreground text from the background luminance.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[tags.ts:13](../../../../resources/js/features/tags/lib/tags.ts#L13), [tags.ts:18](../../../../resources/js/features/tags/lib/tags.ts#L18)

## Formula and rounding

Normalize each RGB channel to c = byte / 255. Linearize as c / 12.92 up to 0.04045, otherwise ((c + 0.055) / 1.055)^2.4. L = 0.2126R + 0.7152G + 0.0722B. Choose white if 1.05 / (L + 0.05) ≥ 4.5, else black. This choice alone does not measure rendered contrast.

## Expected calculation and worked example

For black, all linear channels are zero and white contrast is 1.05 / 0.05 = 21, so white is selected.

## Edge cases

Check colors close to 4.5 after blending with the rendered background.

## Tests

Related scenarios: [test](../../../../tests/e2e/tests/theme-contrast.spec.ts#L6).
