# ACT-70 · Contact payment term limits

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Validate an optional contact payment term before storing it.

## Legal basis

These are application input and selection rules. They establish no statutory requirement.

## Current implementation

[ContactForm.Rules](../../../../actions/contact_forms.go#L75), [UpdateContact](../../../../actions/contact_forms.go#L205) and [importedContact](../../../../actions/contact_exchange.go#L154).

## Formula and rounding

A supplied number of days must be an integer from 0 through 365 when creating, changing or importing a contact. The server validates the value without rounding or clamping.

## Expected calculation and worked example

30 is accepted. 400 exceeds the maximum by 35 days and fails validation.

## Edge cases

An update can omit the field to retain the current term. `null` clears it. Zero supplies an explicit term. See [the browser controls](../browser/WEB-24-payment-term-controls.md) for blank values and negative input.

## Tests

[Saving and retaining 30 days](../../../../tests/feature/api_contacts_test.go#L69), [rejecting 400 days](../../../../tests/feature/api_contacts_test.go#L106), [rejecting text](../../../../tests/feature/api_contacts_test.go#L130) and [importing 365 and rejecting 366](../../../../tests/feature/exchange_test.go#L98).
