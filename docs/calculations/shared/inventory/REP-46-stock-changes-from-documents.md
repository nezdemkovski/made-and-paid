# REP-46 · Stock changes from documents

[Register](../../README.md) · [Shared / inventory](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Apply same-company stock lines to inventory on the document issue date.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[syncInvoiceStock](../../../../actions/inventory_moves.go#L585), [syncExpenseStock](../../../../actions/inventory_moves.go#L599), [LocalUnitPrice](../../../../support/tax/reports/conversion.go#L23)

## Formula and rounding

On issue date an ordinary invoice line negates quantity and an expense line preserves it. Only stock items of the same company qualify. Price = net_unit_price × document rate to five decimals.

## Expected calculation and worked example

An ordinary invoice for two units at EUR 12 net with rate 25 records −2 units at local price 300. The corresponding expense records +2.

## Edge cases

Check a service line and a stock item from a different company.

## Tests

Related scenarios include [invoice stock issues](../../../../tests/feature/inventory_test.go#L366) and [expense receipts](../../../../tests/feature/inventory_test.go#L440).
