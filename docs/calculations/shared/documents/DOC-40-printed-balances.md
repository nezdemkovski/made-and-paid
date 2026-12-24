# DOC-40 · Printed balances

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show the customer the amount still payable.

## Legal basis

**Scope** Czech transactions, December 2026

[VAT Act § 29(1)(i–l)](https://www.zakonyprolidi.cz/cs/2004-235#p29) distinguishes taxable amounts and VAT, including tax in CZK where required. [§ 37a](https://www.zakonyprolidi.cz/cs/2004-235#p37a) addresses previously taxed advances. In the example, 250 is the cash balance after advances and payments. The 150 ordinary payment reduces collection needs without itself reducing the taxable base. Printing an optional local total does not establish that the required CZK tax amount appears.

## Current implementation

[NewInvoicePage](../../../../support/documents/page.go#L219)

## Formula and rounding

Printed amount due uses invoice remaining or estimate total. Advances replace the main page total with payable after advances. Foreign documents may show local totals when enabled and the rate is nonzero.

## Expected calculation and worked example

An invoice of 500 with 100 advanced and 150 paid displays 400 after advances and 250 due.

## Edge cases

Check that an estimate uses its full total as the displayed amount due.

## Tests

Related scenarios: [test](../../../../support/documents/page_test.go#L149).
