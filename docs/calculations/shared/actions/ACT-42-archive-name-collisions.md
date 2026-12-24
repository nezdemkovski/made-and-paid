# ACT-42 · Archive name collisions

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Give each file a distinct archive path.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[archiveNames.unique](../../../../actions/export_archives.go#L107)

## Formula and rounding

In archives compare entry names case-insensitively. For collisions append the first unused integer starting at 2 after a hyphen before the extension.

## Expected calculation and worked example

Two entries named bill.pdf become bill.pdf and bill-2.pdf.

## Edge cases

An existing BILL-2.pdf forces the next suffix to 3.

## Tests

See [exports](../../../../tests/feature/exports_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
