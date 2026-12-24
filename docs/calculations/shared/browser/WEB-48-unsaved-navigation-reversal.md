# WEB-48 · Unsaved navigation reversal

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Return to the current history position when navigation is blocked.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[use-settings-history.ts:9](../../../../resources/js/features/settings/lib/use-settings-history.ts#L9), [use-settings-history.ts:36](../../../../resources/js/features/settings/lib/use-settings-history.ts#L36)

## Formula and rounding

History position uses the browser index or a counter incremented on push and preserved on replacement. Compute target − current and reverse the delta when a pending change blocks navigation.

## Expected calculation and worked example

Moving from browser index 5 to 3 gives delta −2. A blocked change reverses it by +2.

## Edge cases

Check replacement navigation without incrementing the index.

## Tests

Related scenarios: [test](../../../../tests/e2e/tests/settings-navigation.spec.ts#L475).
