# ACT-93 · Mail settings and template lengths

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Bound saved sender settings and reusable email templates.

## Legal basis

The application sets these limits for this workflow. No statutory threshold applies to this product choice.

## Current implementation

[email_settings.go](../../../../actions/email_settings.go#L59) · [email_settings.go](../../../../actions/email_settings.go#L87) · [email_settings.go](../../../../actions/email_settings.go#L215)

## Formula and rounding

Apply a maximum of 255 characters separately to sender name, reply-to, SMTP host, domain, from address, user and password. A template requires a subject up to 255 and a body up to 10,000 characters.

## Expected calculation and worked example

A 255-character subject and a 10,000-character body meet the length checks.

## Edge cases

A 10,001-character template body fails. A document email override has its own body limit.

## Tests

[email_settings_test.go](../../../../tests/feature/email_settings_test.go)

These tests exercise related workflows. Direct coverage of each boundary has not been established.
