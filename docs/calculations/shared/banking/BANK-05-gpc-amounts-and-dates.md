# BANK-05 · GPC amounts and dates

[Register](../../README.md) · [Shared / banking](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Decode fixed-width movement values and two-digit years.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[ParseGPC](../../../../support/statements/gpc.go#L22)

## Formula and rounding

GPC record 075 uses positions 49–60 divided by 100. Codes 1 and 5 negate the amount. Years 70–99 map to 1970–1999, others to 2000–2069. Skip invalid dates.

## Expected calculation and worked example

Minor-unit digits 000000012345 with code 1 and date 311299 produce −123.45 on 31 December 1999.

## Edge cases

Check that year 69 means 2069 and 70 means 1970.

## Tests

See [boundaries](../../../../support/statements/boundaries_test.go#L66) for the related workflow. Coverage of the exact example and boundary above has not been established.
