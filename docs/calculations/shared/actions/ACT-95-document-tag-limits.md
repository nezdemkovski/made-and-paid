# ACT-95 · Document tag limits

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Bound the number of tags and the size of each name.

## Legal basis

The application sets these limits for this workflow. No statutory threshold applies to this product choice.

## Current implementation

[tags.go](../../../../actions/tags.go#L18) · [tags.go](../../../../actions/tags.go#L35) · [tags.go](../../../../actions/tags.go#L45) · [form_rules.go](../../../../actions/form_rules.go#L60)

## Formula and rounding

Allow at most 20 submitted tags. Check each name against a 50-character limit. The standalone name form uses the same maximum.

## Expected calculation and worked example

Twenty names of 50 characters each meet both limits.

## Edge cases

Twenty-one short names fail the count check. One name of 51 characters fails the length check.

## Tests

[tags_test.go](../../../../tests/feature/tags_test.go) · [document_forms_test.go](../../../../tests/feature/document_forms_test.go)

These tests exercise related workflows. Direct coverage of each boundary has not been established.
