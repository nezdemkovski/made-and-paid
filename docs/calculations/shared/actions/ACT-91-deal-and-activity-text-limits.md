# ACT-91 · Deal and activity text limits

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Bound deal fields, next steps and comments.

## Legal basis

The application sets these limits for this workflow. No statutory threshold applies to this product choice.

## Current implementation

[deals.go](../../../../actions/deals.go#L137) · [deals.go](../../../../actions/deals.go#L158) · [deals.go](../../../../actions/deals.go#L190) · [deals.go](../../../../actions/deals.go#L198)

## Formula and rounding

Limit deal and next-step names to 255 characters. Allow up to 5,000 characters for the deal note and 10,000 for a comment.

## Expected calculation and worked example

A 6,000-character comment fits. The same text exceeds the note limit.

## Edge cases

A next step requires a due date as well as a name.

## Tests

[deals_test.go](../../../../tests/feature/deals_test.go) · [deal_step_todos_test.go](../../../../tests/feature/deal_step_todos_test.go)

These tests exercise related workflows. Direct coverage of each boundary has not been established.
