# UI-202 · Printed settlement VAT table

[Register](../../README.md) · [Browser and templates](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 at `8e85d69`

## Purpose

Decide whether an advance settlement needs a second VAT table and which rows it displays.

## Legal basis

The template presents the result of [DOC-26](../payments/DOC-26-vat-balance-after-advances.md), which covers settlement allocation and the applicable legal sources.

## Current implementation

[Advance display data](../../../../support/documents/page.go#L328) · [Summary template](../../../../resources/views/documents/summary.html)

## Formula and rounding

An invoice with advances lists each amount with a minus sign. Any advance with VAT rows enables the second table. For a VAT payer, copy the stored VAT rows after advances when present. Use the main VAT table’s local-column flag to add local bases and tax. This rendering step only formats the supplied amounts.

## Expected calculation and worked example

An invoice of EUR 242 with one taxed advance of EUR 121 displays EUR 121 payable. A supplied residual row of EUR 100 base and EUR 21 VAT appears in the second table.

## Edge cases

A proforma-only advance without VAT rows cannot enable the second table alone. When the table is enabled but the stored residual breakdown is missing, the template has no body rows to print. It never substitutes the original VAT rows.

## Tests

[TestPrintedAdvanceBreakdown](../../../../support/documents/page_test.go#L149) checks taxed and untaxed advances. The missing residual data case with a taxed advance is inferred from the implementation.
