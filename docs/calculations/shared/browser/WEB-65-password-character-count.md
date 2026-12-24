# WEB-65 · Password character count

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Count supplementary characters consistently for the minimum length indicator.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[password-input.tsx:63](../../../../resources/js/components/common/password-input.tsx#L63), [Register.tsx:127](../../../../resources/js/pages/Auth/Register.tsx#L127), [ResetPassword.tsx:52](../../../../resources/js/pages/Auth/ResetPassword.tsx#L52), [Show.tsx:74](../../../../resources/js/pages/Invitations/Show.tsx#L74), [Show.tsx:101](../../../../resources/js/pages/PublicOwnershipTransfers/Show.tsx#L101), [Show.tsx:266](../../../../resources/js/pages/User/Show.tsx#L266)

## Formula and rounding

For the password hint, count Unicode code points with Array.from and compare to the supplied minimum. Native minLength is also set and measures UTF-16 code units, so supplementary characters can differ.

## Expected calculation and worked example

The string “a😀” has two Unicode code points and three UTF-16 units. A minimum of three fails the code-point check.

## Edge cases

Compare the native minLength result with the displayed count.

## Tests

Related workflow: [password-reset.spec.ts](../../../../tests/e2e/tests/password-reset.spec.ts). Coverage of the exact example and boundary above has not been established.
