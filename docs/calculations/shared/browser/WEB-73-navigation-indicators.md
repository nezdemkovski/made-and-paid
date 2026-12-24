# WEB-73 · Navigation indicators

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep navigation labels and counts readable in limited space.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[masthead.tsx:100](../../../../resources/js/components/layout/masthead.tsx#L100), [masthead.tsx:378](../../../../resources/js/components/layout/masthead.tsx#L378), [app-layout.tsx:314](../../../../resources/js/layouts/app-layout.tsx#L314), [shortcut-hints.tsx:20](../../../../resources/js/features/navigation/components/shortcut-hints.tsx#L20)

## Formula and rounding

Keep the active navigation item visible by scrolling the top difference or the smaller bottom and top gaps. Cap the open count at 99+. Use smaller headings above 30 characters. Show shortcut prefix hints after 280 ms.

## Expected calculation and worked example

An open count of 104 displays 99+ and a 31-character heading uses the smaller style.

## Edge cases

Check exactly 99 items and a 30-character heading.

## Tests

Related workflow: [navigation.spec.ts](../../../../tests/e2e/tests/navigation.spec.ts). Coverage of the exact example and boundary above has not been established.
