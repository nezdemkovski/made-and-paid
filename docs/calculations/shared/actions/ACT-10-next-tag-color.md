# ACT-10 · Next tag color

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Cycle the default color through the palette.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[nextTagColor](../../../../actions/tags.go#L299)

## Formula and rounding

The next tag color uses the current tag count modulo palette length as a zero-based index.

## Expected calculation and worked example

Seven existing tags and three colors yield index 7 mod 3 = 1.

## Edge cases

A multiple of the palette length returns index zero.

## Tests

See [tags](../../../../tests/feature/tags_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
