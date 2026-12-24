# SUP-27 · Email recipient count

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Enforce the recipient limit before validating individual addresses.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[addresses.go](../../../../support/emails/addresses.go#L23)

## Formula and rounding

Count nonempty tokens separated by commas, semicolons or whitespace before syntax checks. Duplicates count. Reject counts above the supplied maximum. The copies limit is three.

## Expected calculation and worked example

With a maximum of three, four nonempty addresses produce the too-many-addresses error.

## Edge cases

Check that repeated addresses count individually and empty separators do not.

## Tests

Related scenarios: [test](../../../../support/emails/emails_test.go#L41).
