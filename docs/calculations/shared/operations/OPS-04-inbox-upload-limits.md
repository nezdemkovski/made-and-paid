# OPS-04 · Inbox upload limits

[Register](../../README.md) · [Shared / operations](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 at `8e85d69`

## Purpose

Distinguish the decoded file from the request body.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[API validation](../../../../handlers/api/inboxfiles/inboxfiles.go#L34), [web form](../../../../handlers/inboxfiles/inboxfiles.go#L19), [body size](../../../../routes/api_expenses.go#L20)

## Formula and rounding

Inbox files are limited to 4,096 KiB. An API data URL must decode to 1–4,194,304 bytes. A supplied API filename is limited to 255 Unicode code points. The entire API request body has a separate 6 MiB limit.

## Expected calculation and worked example

A 4,194,304-byte decoded attachment meets the file limit.

## Edge cases

One additional decoded byte exceeds it.

## Tests

Related workflow: [inbox_limits_test.go](../../../../tests/feature/inbox_limits_test.go). Coverage of the exact example and boundary above has not been established.
