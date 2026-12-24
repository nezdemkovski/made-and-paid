# ACT-77 · Document line patch limits

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `8e85d69`

## Purpose

Constrain supplied labels when editing one line by ID.

## Legal basis

This is an application limit.

## Current implementation

[line_changes.go](../../../../actions/line_changes.go)

## Formula and rounding

Check each supplied name against 1,000 characters and each unit label against 50. The target ID must be a version 7 UUID.

## Expected calculation and worked example

A 50-character unit label fits. A 51-character unit exceeds its own cap even if the line name contains only one letter.

## Edge cases

An omitted field retains its original value. Combining line changes with a full replacement is a separate conflict.

## Tests

[api_line_changes_test.go](../../../../tests/feature/api_line_changes_test.go)

TestTheAPIChangesOneLineWithoutReplacingItsNeighbours exercises selective updates. The label endpoints are not directly asserted.
