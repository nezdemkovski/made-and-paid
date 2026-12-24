# DOC-02 · Percentage point conversion

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Preserve the entered rate when passing values through GOBL.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[ToPercentage](../../../../support/money/money.go#L30)

## Formula and rounding

Pass percentage points to GOBL with a percent suffix. Trim trailing zeroes on return.

## Expected calculation and worked example

7.12500 percentage points becomes a factor of 0.07125 and returns as 7.125.

## Edge cases

Check a rate below one percentage point.

## Tests

Related scenarios: [test](../../../../support/money/money_test.go#L40).
