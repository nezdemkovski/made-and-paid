# OPS-10 · Visit result retention

[Register](../../README.md) · [Shared / operations](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Bound the lifetime and count of pending visit results.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Visit flash](../../../../bootstrap/visit_flash.go#L39), [retention](../../../../bootstrap/visit_flash.go#L70)

## Formula and rounding

Visit results expire at now + two minutes. Discard entries at or past expiry and retain the last eight by slicing from max(0, length − 8).

## Expected calculation and worked example

Appending a ninth current result retains entries 2 through 9.

## Edge cases

A result expiring now is discarded.

## Tests

See [sessions](../../../../tests/feature/sessions_test.go#L158) for the related workflow. Coverage of the exact example and boundary above has not been established.
