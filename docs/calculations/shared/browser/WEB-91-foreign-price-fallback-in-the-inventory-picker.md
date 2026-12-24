# WEB-91 · Foreign price fallback in the inventory picker

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Trace the amount copied to a document line when the catalogue has no matching foreign price.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[serverFallback](../../../../actions/inventory_moves.go#L550), [picker](../../../../resources/js/features/inventory/components/inventory-picker.tsx#L91), [lineInsertion](../../../../resources/js/features/invoices/components/lines-editor.tsx#L275)

## Formula and rounding

The picker formats the returned unit price with up to five decimal places in the requested currency or, if absent, local currency. The editor copies the original amount into a line of quantity one. Neither step uses unit_price_defined_for_currency or applies an exchange rate.

## Expected calculation and worked example

A CZK item priced at 200 with no USD catalogue price returns 200.00 and a false flag for USD. The picker labels that amount in USD and inserts 200.00 into the USD line.

## Edge cases

This can relabel a local amount as foreign. Confirm the intended fallback before relying on such a suggested price. A matching foreign price avoids this ambiguity.

## Tests

Related scenarios in [inventory](../../../../tests/feature/inventory_test.go#L335), [inventory](../../../../tests/e2e/tests/inventory.spec.ts#L483). Exact boundary coverage has not been established.
