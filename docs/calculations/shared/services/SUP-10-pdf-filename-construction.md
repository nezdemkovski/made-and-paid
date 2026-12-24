# SUP-10 · PDF filename construction

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Create a filesystem-friendly filename with an optional company prefix.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[slug.go](../../../../support/documents/slug.go#L17)

## Formula and rounding

For a prefixed PDF name, convert the company to an ASCII slug, keep at most 40 bytes and substitute company if empty. Replace disallowed runs in the document number with a hyphen.

## Expected calculation and worked example

Company Example Studio and number FA 7/2026 produce example-studio-FA-7-2026.pdf when prefixed.

## Edge cases

Check that a company name containing only punctuation uses company as the prefix.

## Tests

Related scenarios: [test](../../../../support/documents/format_test.go#L55).
