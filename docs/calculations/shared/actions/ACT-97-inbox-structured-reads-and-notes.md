# ACT-97 · Inbox structured reads and notes

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Bound the memory used to inspect structured files and the size of an inbox note.

## Legal basis

The application sets these limits for this workflow. No statutory threshold applies to this product choice.

## Current implementation

[inbox.go](../../../../actions/inbox.go#L32) · [inbox.go](../../../../actions/inbox.go#L191) · [inbox.go](../../../../actions/inbox.go#L381)

## Formula and rounding

Check the stored size against 16 × 1,024² = 16,777,216 bytes before structured parsing. Apply the same maximum to the storage read. Limit notes separately to 1,000 characters.

## Expected calculation and worked example

A recorded size of 16,777,217 bytes skips the structured read.

## Edge cases

A supported file at exactly 16 MiB passes this size gate. Normal inbox uploads still have a smaller independent limit.

## Tests

[inbox_test.go](../../../../tests/feature/inbox_test.go) · [inbox_limits_test.go](../../../../tests/feature/inbox_limits_test.go)

These tests exercise related workflows. Direct coverage of each boundary has not been established.
