# ACT-40 · Export selection

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Count eligible documents once even when IDs repeat.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[IDList](../../../../actions/exports.go#L55), [exportedInvoices](../../../../actions/exports.go#L236), [exportedExpenses](../../../../actions/exports.go#L263)

## Formula and rounding

Text selection keeps the first 1,000 valid positive IDs, including repeats. Explicit IDs bypass period, contact, type and status filters but retain company and live-document restrictions. Without IDs, the invoice type also includes corrections. Count matching rows, so repeated IDs do not multiply records.

## Expected calculation and worked example

Explicit IDs 4, 4 and 7 for two eligible invoices return two rows.

## Edge cases

An ID from another company remains excluded.

## Tests

See [export selection](../../../../tests/feature/export_selection_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
