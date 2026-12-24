# ACT-09 · Tag usage by document type

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show link counts for invoices and expenses separately.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[TagUsagesOf](../../../../actions/tags.go#L63)

## Formula and rounding

Tag management counts raw invoice and expense links separately, without joining document status or counting estimate links.

## Expected calculation and worked example

Three invoice links, two expense links and one quote link display 3 and 2.

## Edge cases

A linked cancelled invoice still counts.

## Tests

See [tags](../../../../tests/feature/tags_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
