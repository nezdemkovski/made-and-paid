# SUP-14 · Statement number normalization

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Parse localized money values without converting the currency.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[csv.go](../../../../support/statements/csv.go#L79), [statements.go](../../../../support/statements/statements.go#L47)

## Formula and rounding

An empty field means zero. Normalize special spaces and Unicode minus. Strip one recognized currency label without conversion. Parentheses and a leading minus indicate negative values. A leading plus is accepted. A lone comma or dot is decimal, so 1,234 means 1.234. Remove grouped thousands only when the grouping pattern matches. Normalize negative zero to zero.

## Expected calculation and worked example

The text EUR 1.234,56 becomes 1234.56, while 1,234 alone becomes 1.234.

## Edge cases

Check that an invalid three-letter currency label fails parsing.

## Tests

Related scenarios: [test](../../../../support/statements/statements_test.go#L76).
