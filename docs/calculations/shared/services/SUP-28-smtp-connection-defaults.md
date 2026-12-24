# SUP-28 · SMTP connection defaults

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Choose a mail server port and limit connection duration.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[presets.go](../../../../support/emails/presets.go#L32), [smtp.go](../../../../support/smtp/smtp.go#L43), [smtp.go](../../../../support/smtp/smtp.go#L149)

## Formula and rounding

Unknown email domains suggest smtp plus the domain on secure port 465. SMTP URLs default to 465 for smtps and 587 otherwise unless an explicit port wins. The connection deadline is now + twice the 30-second timeout.

## Expected calculation and worked example

An smtps URL without a port selects 465. A connection established at 10:00:00 receives a deadline of 10:01:00.

## Edge cases

Check that an explicitly configured port overrides the scheme default.

## Tests

Related scenarios: [test](../../../../support/smtp/smtp_test.go#L16).
