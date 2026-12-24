# WEB-81 · Ribbon spacing and motion

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Fit labels along the ribbon and offset their animation phases.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Home.tsx:133](../../../../resources/js/pages/Home.tsx#L133), [Home.tsx:165](../../../../resources/js/pages/Home.tsx#L165), [Home.tsx:178](../../../../resources/js/pages/Home.tsx#L178)

## Formula and rounding

Sample the ribbon at 65 reverse distances and derive tangent angles from neighboring points ±1 unit. Scale widths by min(1, (length − 30 × count) / total width). Divide unused length evenly. Offset each animation by −duration × (1 − center / length).

## Expected calculation and worked example

A path of 300 units, three labels and 300 units of text width yield a scale of (300 − 90) / 300 = 0.7.

## Edge cases

Check a path with enough room for full-size labels.

## Tests

Related scenarios: [test](../../../../tests/e2e/tests/home.spec.ts#L76).
