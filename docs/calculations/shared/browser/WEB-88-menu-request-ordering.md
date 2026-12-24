# WEB-88 · Menu request ordering

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Prevent stale settings content from replacing the current menu.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[settings-layout.tsx:56](../../../../resources/js/layouts/settings-layout.tsx#L56), [settings-layout.tsx:86](../../../../resources/js/layouts/settings-layout.tsx#L86), [settings-layout.tsx:129](../../../../resources/js/layouts/settings-layout.tsx#L129)

## Formula and rounding

Increment a menu request counter and show loaded settings content only if the captured counter still matches. Return focus to the prior connected field when in the menu without a rendered heading, otherwise remember the active HTML element when available.

## Expected calculation and worked example

Requests 4 and 5 finish in reverse order. Only response 5 can update the menu.

## Edge cases

Close the menu after the previous focus target has been removed.

## Tests

Related workflow: [settings-navigation.spec.ts](../../../../tests/e2e/tests/settings-navigation.spec.ts). Coverage of the exact example and boundary above has not been established.
