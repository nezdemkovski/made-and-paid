# OPS-03 · Bank statement upload limit

[Register](../../README.md) · [Shared / operations](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Apply the same size bound before preview and import.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Preview](../../../../handlers/statementpreviews/statementpreviews.go#L13), [import](../../../../handlers/statements/statements.go#L31)

## Formula and rounding

Both statement preview and import limit the file to 10 × 1,024 KiB. CSV column indices start at zero.

## Expected calculation and worked example

10,240 KiB reaches the limit on both paths.

## Edge cases

10,241 KiB exceeds it.

## Tests

Related workflow: [bank_pairing_test.go](../../../../tests/feature/bank_pairing_test.go). Coverage of the exact example and boundary above has not been established.
