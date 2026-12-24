# ACT-41 · Attachment archive coverage

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Report how many selected expenses were omitted from an archive.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[expense ZIP](../../../../actions/exports.go#L721), [lockExportedDocuments](../../../../actions/exports.go#L373)

## Formula and rounding

An expense attachment ZIP counts distinct expenses with files. Omitted = matching expenses − distinct included expenses. Reject an empty bundle. When locking an export, compare selected count, document versions and the attachment-to-expense mapping.

## Expected calculation and worked example

Five expenses, with three attachments on one and one on another, give two included and three omitted.

## Edge cases

No included expenses means no archive.

## Tests

See [exports](../../../../tests/feature/exports_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
