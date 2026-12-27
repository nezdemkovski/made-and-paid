# ACT-85 · Contact name and external ID lengths

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Keep the same limits for contact creation, changes and CSV imports.

## Legal basis

The application sets these limits for this workflow. No statutory threshold applies to this product choice.

## Current implementation

[contact_forms.go](../../../../actions/contact_forms.go#L77)

## Formula and rounding

Apply separate maxima of 255 characters to name and custom ID.

## Expected calculation and worked example

A 200-character name and a 100-character custom ID both pass.

## Edge cases

A 256-character custom ID fails even with a short name.

## Tests

[exchange_test.go](../../../../tests/feature/exchange_test.go#L98) checks a 255-character name and rejects 256 characters. [contacts_test.go](../../../../tests/feature/contacts_test.go) · [api_contacts_test.go](../../../../tests/feature/api_contacts_test.go)

The last two exercise related workflows. Direct coverage of the custom ID boundary has not been established.
