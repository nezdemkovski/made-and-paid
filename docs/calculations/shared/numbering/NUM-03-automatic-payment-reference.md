# NUM-03 · Automatic payment reference

[Register](../../README.md) · [Shared / numbering](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Derive a short numeric reference from a document number.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[PaymentReference](../../../../support/numbering/format.go#L193)

## Formula and rounding

Where enabled, derive the payment reference from the last ten ASCII digits of the document number, keeping all digits if fewer.

## Expected calculation and worked example

INV-2026-12345678 contains twelve digits and produces the final ten, 2612345678.

## Edge cases

Check that a shorter reference preserves leading zeroes.

## Tests

[Payment reference cases](../../../../support/numbering/format_test.go#L86) cover stripping separators and taking the last ten of eleven digits. Leading zeros follow from keeping the result as text.
