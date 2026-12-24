# SUP-16 · CSV movement identity

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep repeated transactions distinct while recognizing a reimport.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[statements.go](../../../../support/statements/statements.go#L36), [csv.go](../../../../support/statements/csv.go#L249)

## Formula and rounding

Remove nondigits and leading zeroes from CSV references. Prefer the bank’s external ID. Otherwise fingerprint normalized amount, date with original suffix, reference and fields. Blank the unused zero side of split amounts. Number repeated fingerprints from one per import.

## Expected calculation and worked example

Two identical rows without bank IDs and with reference VS-0012 use reference 12 and the same fingerprint with suffixes 1 and 2.

## Edge cases

Check that formatting changes from 12.00 to 12 do not change the fingerprint.

## Tests

Related scenarios: [test](../../../../support/statements/csv_test.go#L30).
