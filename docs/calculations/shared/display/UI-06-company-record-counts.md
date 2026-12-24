# UI-06 · Company record counts

[Register](../../README.md) · [Shared / display](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show independent totals for contacts and sales pipelines.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[counts](../../../../actions/record_counts.go#L11)

## Formula and rounding

Count contacts and deal pipelines separately within the current company.

## Expected calculation and worked example

A company with 8 contacts and 2 pipelines returns counts of 8 and 2.

## Edge cases

Add a contact in another company and verify both counts remain unchanged.

## Tests

See [contact overview](../../../../tests/feature/contact_overview_test.go) and [deals](../../../../tests/feature/deals_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
