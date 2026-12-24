# SUP-13 · Statement column detection

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Find the separator and map bank statement headers to fields.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[csv.go](../../../../support/statements/csv.go#L70), [csv.go](../../../../support/statements/csv.go#L161)

## Formula and rounding

Count semicolons, commas and tabs on the first physical line. Choose the most frequent in that tie order. Skip blank records. Use the first matching header per field, excluding debit and credit labels from the general amount match.

## Expected calculation and worked example

Date, Credit amount and Debit amount separated by two semicolons select semicolon and separate credit and debit columns.

## Edge cases

Check that equal comma and semicolon counts favor semicolon.

## Tests

Related scenarios: [test](../../../../support/statements/statements_test.go#L49).
