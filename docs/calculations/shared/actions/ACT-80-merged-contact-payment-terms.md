# ACT-80 · Merged contact payment terms

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `8e85d69`

## Purpose

Preserve the chosen contact’s payment terms when combining two records.

## Legal basis

This is an application limit.

## Current implementation

[contact_merges.go](../../../../actions/contact_merges.go)

## Formula and rounding

PostgreSQL selects the first non-null value from the kept and removed contacts’ due-day fields. No averaging or rounding occurs.

## Expected calculation and worked example

Keeping a zero-day term and merging a contact with 30 days yields zero days. If the kept term is null, the same merge yields 30 days.

## Edge cases

Two null terms leave the result unset. Text fields can fall back on empty strings. Identity types are imported only for matching countries and absent types. Differing contact roles become the combined role.

## Tests

[contact_merges_test.go](../../../../tests/feature/contact_merges_test.go)

The merge and cross-account tests cover the workflow. The zero versus null distinction needs a dedicated assertion.
