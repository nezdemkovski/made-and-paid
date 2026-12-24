# WEB-12 · Movement price selection

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Choose a price appropriate to the movement direction.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[move-form.tsx:146](../../../../resources/js/features/inventory/components/move-form.tsx#L146)

## Formula and rounding

Use retail for outgoing and purchase for incoming moves. Request a foreign quote only with date, price and no explicit native price. Accept matching price, date and currency. Submit null native price for local currency.

## Expected calculation and worked example

With purchase price 8 and retail price 12, an outgoing movement defaults to 12 and an incoming one to 8.

## Edge cases

Change currency while a foreign quote is pending.

## Tests

Related workflow: [inventory.spec.ts](../../../../tests/e2e/tests/inventory.spec.ts). Coverage of the exact example and boundary above has not been established.
