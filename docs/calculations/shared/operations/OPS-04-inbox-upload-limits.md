# OPS-04 · Inbox upload limits

[Register](../../README.md) · [Shared / operations](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 27 December 2026

## Purpose

Distinguish the uploaded file from the request body.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Upload form](../../../../actions/inbox.go#L125) shared by the [API](../../../../handlers/api/inboxfiles/inboxfiles.go#L23) and the [web form](../../../../handlers/inboxfiles/inboxfiles.go#L12), [API request size](../../../../routes/api_expenses.go#L39)

## Formula and rounding

Inbox files are limited to 4,096 KiB, or 4,194,304 bytes. File names are limited to 255 Unicode code points. An API request may carry up to 26 MiB, so a file between the two limits gets a validation error that names the file limit.

## Expected calculation and worked example

A 4,194,304-byte file meets the file limit.

## Edge cases

One additional byte exceeds it. A name of 256 code points is refused.

## Tests

[api_expenses_test.go](../../../../tests/feature/api_expenses_test.go) uploads files of 4,194,304 and 4,194,305 bytes and names of 255 and 256 code points.
