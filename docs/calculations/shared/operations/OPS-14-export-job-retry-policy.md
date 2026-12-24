# OPS-14 · Export job retry policy

[Register](../../README.md) · [Shared / operations](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Limit export execution time and attempts.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Exports](../../../../jobs/exports.go#L39)

## Formula and rounding

Export jobs allow three tries with delays of 15 seconds and one minute and a ten-minute timeout. Cleanup after cancellation gets five seconds.

## Expected calculation and worked example

Three attempts allow two backoffs totaling 75 seconds.

## Edge cases

The third failure has no further automatic retry.

## Tests

Related workflow: [export_queue_test.go](../../../../tests/feature/export_queue_test.go). Coverage of the exact example and boundary above has not been established.
