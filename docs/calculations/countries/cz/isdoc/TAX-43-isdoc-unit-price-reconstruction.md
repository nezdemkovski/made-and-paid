# TAX-43 · ISDOC unit price reconstruction

[Register](../../../README.md) · [Czechia / isdoc](../../../tax.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Recover a missing or inconsistent unit price from the line net.

## Legal basis

**Scope** ISDOC 6.0.2

[XSD, InvoiceLineType](https://isdoc.cz/6.0.2/doc-en/isdoc-invoice-6_0_2_xsd) defines local UnitPrice and foreign LineExtensionAmountCurr.

[documentLine](../../../../../support/tax/countries/cz/isdoc/parse.go#L227) defaults quantity to 1. For nonzero quantity, missing price or a two-place product differing from net triggers net / quantity at five places. Foreign net takes priority. A net of 100 over 3 gives 33.33333. Check large quantities and currencies with three decimal places.

## Current implementation

[documentLine](../../../../../support/tax/countries/cz/isdoc/parse.go#L227)

## Formula and rounding

Default quantity to 1. For foreign documents start with the foreign net. If absent, require a positive quote and convert the local net, falling back to the local unit price when net is missing. Given a net and nonzero quantity, derive a price when none exists or the product rounded to two decimals differs from net. Use decimal.Div before rescaling to five places. A missing final price becomes zero. If VAT is inapplicable and the local tax amount is absent or zero, set the rate to zero.

## Expected calculation and worked example

A net of 100 over three units without a usable price gives 33.33333 per unit.

## Edge cases

Check zero quantity to avoid division by zero.

## Tests

Related scenarios: [test](../../../../../support/tax/countries/cz/isdoc/parse_test.go#L195).
