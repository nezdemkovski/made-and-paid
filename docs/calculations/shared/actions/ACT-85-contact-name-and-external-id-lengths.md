# ACT-85 · Contact name and external ID lengths

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Keep the same limits for contact creation and changes.

## Legal basis

The application sets these limits for this workflow. No statutory threshold applies to this product choice.

## Current implementation

[contact_forms.go](../../../../actions/contact_forms.go#L80) · [contact_changes.go](../../../../actions/contact_changes.go#L63)

## Formula and rounding

Apply separate maxima of 255 characters to name and custom ID.

## Expected calculation and worked example

A 200-character name and a 100-character custom ID both pass.

## Edge cases

A 256-character custom ID fails even with a short name.

## Tests

[contacts_test.go](../../../../tests/feature/contacts_test.go) · [api_contacts_test.go](../../../../tests/feature/api_contacts_test.go)

These tests exercise related workflows. Direct coverage of each boundary has not been established.
