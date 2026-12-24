# UI-201 · Printed VAT currency columns

[Register](../../README.md) · [Browser and templates](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 at `8e85d69`

## Purpose

Determine which amounts appear beside the rate on each row of the printed VAT summary.

## Legal basis

This rule describes display choices only. See [DOC-40](../documents/DOC-40-printed-balances.md) for the legal context of local tax amounts.

## Current implementation

[Page construction](../../../../support/documents/page.go#L259) · [Row formatting](../../../../support/documents/page.go#L314) · [Summary template](../../../../resources/views/documents/summary.html)

## Formula and rounding

Build the VAT table when the supplier snapshot marks a VAT payer and at least one VAT row exists. The four standard columns are rate, base, VAT and total. Add local base and local VAT when document and local currencies differ and the document is not a proforma. Format stored figures in their respective currencies without recalculating the exchange rate.

## Expected calculation and worked example

A EUR invoice with local currency CZK and stored values of EUR 100 base, EUR 21 VAT, CZK 2,500 base and CZK 525 VAT shows six columns. The corresponding proforma shows four.

## Edge cases

The separate local total requires the domestic totals setting and a nonzero exchange rate. Neither condition controls the two local VAT columns. A zero rate still counts as a row.

## Tests

[TestPrintedTotals](../../../../support/documents/page_test.go#L118) checks a foreign invoice, a proforma and missing rows. It changes the domestic totals setting and the document kind together.
