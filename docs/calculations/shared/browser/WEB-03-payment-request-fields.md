# WEB-03 · Payment request fields

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Send only applicable payment amounts and references.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[payment-values.ts:32](../../../../resources/js/features/payments/lib/payment-values.ts#L32), [payment-fields.tsx:148](../../../../resources/js/features/payments/components/payment-fields.tsx#L148)

## Formula and rounding

Normalize payment amounts. Omit an unset paid override and blank local amount. Send a truthy bank account ID whenever an accounts array is supplied, even if the ID no longer matches an entry. Include account amount only for a selected account flagged foreign. Convert an empty payment reference to null.

## Expected calculation and worked example

With amount “12,5”, a local bank and blank reference, submit “12.5”, omit account amount and send a null reference.

## Edge cases

Clear an earlier foreign account and check the submitted fields.

## Tests

Related workflow: [payment-accounts.spec.ts](../../../../tests/e2e/tests/payment-accounts.spec.ts). Coverage of the exact example and boundary above has not been established.
