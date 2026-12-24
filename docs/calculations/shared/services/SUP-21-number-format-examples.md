# SUP-21 · Number format examples

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Preview the start and end of a valid document sequence.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[format.go](../../../../support/numbering/format.go#L49), [format.go](../../../../support/numbering/format.go#L89), [format.go](../../../../support/numbering/format.go#L207)

## Formula and rounding

Require exactly one sequence of one to ten d characters. Render the sequence left-padded to the requested width. Preview 1, 2 and 10^width − 1. Invalid formats give no examples.

## Expected calculation and worked example

INV-#ddd# produces INV-001, INV-002 and INV-999 as examples.

## Edge cases

Check that a format with two sequence tokens yields no examples.

## Tests

Related scenarios: [test](../../../../support/numbering/format_test.go#L76).
