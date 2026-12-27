# WEB-53 · Client countdowns

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show remaining time without negative countdowns.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[live.ts:86](../../../../resources/js/lib/live.ts#L86), [download-export.ts:21](../../../../resources/js/features/invoices/lib/download-export.ts#L21), [ForgotPassword.tsx:43](../../../../resources/js/pages/Auth/ForgotPassword.tsx#L43), [ForgotPassword.tsx:63](../../../../resources/js/pages/Auth/ForgotPassword.tsx#L63)

## Formula and rounding

Pending foreground updates schedule catch-up after two seconds. Revoke the download URL after one second. Password reset resend uses a 60-second deadline and displays max(0, ceil((deadline − now) / 1,000)).

## Expected calculation and worked example

A password reset deadline 1,501 ms away displays two seconds. Once past the deadline it displays zero.

## Edge cases

Check the last millisecond before expiry.

## Tests

Related scenarios: [test](../../../../tests/e2e/tests/password-reset.spec.ts#L46).
