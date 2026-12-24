# WEB-82 · Wordmark clipping and pause

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Reveal the correct part of each letter and pause unseen animation.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[wordmark.ts:6](../../../../resources/js/components/layout/wordmark.ts#L6), [runner.tsx:22](../../../../resources/js/features/home/runner.tsx#L22), [offscreen.ts:3](../../../../resources/js/features/home/offscreen.ts#L3)

## Formula and rounding

Split eight wordmark paths into groups of four. Letter viewport width equals adjacent cut positions’ difference. The offscreen observer sets the pause attribute when the element is outside the viewport.

## Expected calculation and worked example

Eight paths form two groups of four. Adjacent cuts at 40 and 65 produce a width of 25.

## Edge cases

Scroll the element fully offscreen and back.

## Tests

Related scenarios: [test](../../../../tests/e2e/tests/home.spec.ts#L48).
