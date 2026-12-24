# WEB-49 · Changed settings payload

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Submit only values that have changed.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[changed-settings.ts:7](../../../../resources/js/features/settings/lib/changed-settings.ts#L7), [Show.tsx:202](../../../../resources/js/pages/Appearance/Show.tsx#L202), [Show.tsx:33](../../../../resources/js/pages/NotificationSettings/Show.tsx#L33)

## Formula and rounding

Save changed settings by comparing current and original values with strict inequality. Appearance sends changed pairs. Notification groups send only changed email choices.

## Expected calculation and worked example

With original email flags true and false, changing them to true and true submits only the second choice.

## Edge cases

Toggle a value back to its original state.

## Tests

Related workflow: [settings-integrity.spec.ts](../../../../tests/e2e/tests/settings-integrity.spec.ts). Coverage of the exact example and boundary above has not been established.
