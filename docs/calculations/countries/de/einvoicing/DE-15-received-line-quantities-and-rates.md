# DE-15 · Received line quantities and rates

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Prefill expense rows from parsed line items.

## Legal basis

Product mapping. [Federal Ministry of Finance e-invoicing FAQ](https://www.bundesfinanzministerium.de/Content/DE/FAQ/e-rechnung.html) explains the use of the structured part of a hybrid invoice.

## Current implementation

[read.go](../../../../../support/tax/countries/de/xinvoice/read.go) · [received.go](../../../../../support/tax/country/received.go) · [expense_prefills.go](../../../../../actions/expense_prefills.go)

## Formula and rounding

Copy the GOBL quantity and any item price as exact decimals. For [credit notes](DE-26-german-correction-direction.md), negate the quantity once while keeping the price unchanged. Use the item name and omit the generic unit one. Convert the VAT percentage to percentage points. Default the rate to zero if no percentage was supplied. The expense uses net unit prices.

## Expected calculation and worked example

10 units priced at EUR 180 with 19% VAT produce a row with quantity 10, price 180.00 and rate 19.

## Edge cases

No parsed rows leaves the initial form rows in place. Check discounts and charges against the control totals. This mapping does not allocate document-level adjustments to rows.

## Tests

[German completeness scenarios](../../../../../support/documents/german_completeness_test.go) · [xinvoice_test.go](../../../../../support/tax/countries/de/xinvoice/xinvoice_test.go) · [einvoices_test.go](../../../../../tests/feature/einvoices_test.go)
