# ACT-79 · Number series pattern length

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `8e85d69`

## Purpose

Bound the pattern entered in the series editor before expanding the next number.

## Legal basis

This is an application limit.

## Current implementation

[numberseries.go](../../../../handlers/numberseries/numberseries.go)

## Formula and rounding

Check the raw pattern against 60 characters on creation and on changes. Validate the token syntax separately. Creation requires a format.

## Expected calculation and worked example

The pattern `#yyyy#-#dddd#` uses 13 characters and can expand to the nine-character number `2026-0001`.

## Edge cases

A short output cannot rescue an oversized pattern. An unknown token can invalidate a short pattern.

## Tests

[number_series_test.go](../../../../tests/feature/number_series_test.go)

Default patterns and exhausted series have coverage. The 60-character input boundary is separate from sequence exhaustion.
