# ACT-96 · Document and template form limits

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Bound document identifiers, line collections and references in shared forms.

## Legal basis

The application sets these limits for this workflow. No statutory threshold applies to this product choice.

## Current implementation

[form_rules.go](../../../../actions/form_rules.go#L62) · [form_rules.go](../../../../actions/form_rules.go#L75) · [form_rules.go](../../../../actions/form_rules.go#L97) · [form_rules.go](../../../../actions/form_rules.go#L113) · [form_rules.go](../../../../actions/form_rules.go#L133) · [form_rules.go](../../../../actions/form_rules.go#L150)

## Formula and rounding

Limit lines and line changes to 500 per supplied collection. Custom IDs and schedule names allow 255 characters, document numbers 50 and order or original numbers 100 where supported. Invoices accept up to 50 tax document IDs.

## Expected calculation and worked example

An invoice with 500 lines and 50 tax document IDs meets both size checks.

## Edge cases

A 51-character document number exceeds its limit even when the order number is empty. Source conflicts and line content are checked separately.

## Tests

[document_forms_test.go](../../../../tests/feature/document_forms_test.go) · [api_line_changes_test.go](../../../../tests/feature/api_line_changes_test.go)

These tests exercise related workflows. Direct coverage of each boundary has not been established.
