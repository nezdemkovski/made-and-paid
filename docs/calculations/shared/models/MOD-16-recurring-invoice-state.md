# MOD-16 · Recurring invoice state

[Register](../../README.md) · [Shared / models](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Identify when a schedule has passed its final permitted date.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Finished and State](../../../../models/generator.go#L86)

## Formula and rounding

A recurring invoice template finishes only if both dates exist and the next occurrence is strictly after the end. Finished takes precedence over active, then paused. A nonrecurring template exposes neither state nor next occurrence.

## Expected calculation and worked example

An active schedule ending June 30 with next date July 1 is finished.

## Edge cases

A next date equal to the end is still eligible.

## Tests

Related scenarios: [generator tests](../../../../tests/feature/generators_test.go).
