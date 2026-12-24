# SUP-22 · Existing document number parsing

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Recover the series period and sequence from a formatted number.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[format.go](../../../../support/numbering/format.go#L113)

## Formula and rounding

Parse exact token widths and literal prefixes, rejecting leftover characters. Two-digit years inherit the issue century and a lone month inherits the issue year. The last year and month tokens win. This extracts digit strings without calendar validation.

## Expected calculation and worked example

With issue year 2026, #yy#-#mm#-#ddd# parses 25-03-007 as March 2025 and sequence 7.

## Edge cases

Check that extra trailing digits prevent a successful parse.

## Tests

Related scenarios: [test](../../../../support/numbering/format_test.go#L95).
