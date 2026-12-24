# WEB-61 · Deal board movement

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep stage movement and horizontal scrolling aligned.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Board.tsx:76](../../../../resources/js/pages/Deals/Board.tsx#L76), [Board.tsx:210](../../../../resources/js/pages/Deals/Board.tsx#L210), [Board.tsx:226](../../../../resources/js/pages/Deals/Board.tsx#L226)

## Formula and rounding

Exclude the current stage from move targets. Cycle tints by index modulo palette length. Enable board arrows when over one pixel remains in that direction. Scroll by first column width plus 16 px.

## Expected calculation and worked example

With first column width 240 px, one step scrolls 256 px and excludes the current stage from move targets.

## Edge cases

Check exactly one pixel of remaining scroll distance.

## Tests

Related workflow: [deals.spec.ts](../../../../tests/e2e/tests/deals.spec.ts). Coverage of the exact example and boundary above has not been established.
