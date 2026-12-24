# WEB-80 · Receipt animation timing

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Stagger receipt digits and space stamp marks consistently.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[illustration.tsx:98](../../../../resources/js/features/home/illustration.tsx#L98), [illustration.tsx:245](../../../../resources/js/features/home/illustration.tsx#L245), [illustration.tsx:266](../../../../resources/js/features/home/illustration.tsx#L266)

## Formula and rounding

Position each wheel at start + index × step plus a gap for the last three digits. Delay by 60 ms per index. Clamp downward drag / width × 0.48 to 0–1. Rotate each of 22 stamp marks by index × 16.36°.

## Expected calculation and worked example

Digit index 3 starts after 180 ms. Stamp mark index 3 rotates 49.08°.

## Edge cases

Drag upward and check that the interaction value stays at zero.

## Tests

Related scenarios: [test](../../../../tests/e2e/tests/home.spec.ts#L141).
