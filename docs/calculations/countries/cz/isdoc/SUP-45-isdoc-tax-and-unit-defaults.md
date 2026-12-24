# SUP-45 · ISDOC tax and unit defaults

[Register](../../../README.md) · [Czechia / isdoc](../../../support.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` and the working tree

## Purpose

Interpret imported tax flags and generic piece units consistently.

## Legal basis

**Scope** ISDOC 6.0.2

[ISDOC 6.0.2](https://isdoc.cz/6.0.2/doc/isdoc.html) § 4.1.5 allows an outside-VAT line on a taxable document. The [ISDOC schema](https://isdoc.cz/6.0.2/doc-en/isdoc-invoice-6_0_2_xsd) makes this flag optional on a line. A taxable document may contain non-taxable items. The opposite combination is prohibited. The imported expense retains an outside-VAT marker on each such item.

## Current implementation

[parse.go line 132](../../../../../support/tax/countries/cz/isdoc/parse.go#L132), [parse.go line 214](../../../../../support/tax/countries/cz/isdoc/parse.go#L227)

[Received line](../../../../../support/tax/country/received.go) · [Expense prefill](../../../../../actions/expense_prefills.go) · [Stored line](../../../../../models/document.go) · [GOBL tax category](../../../../../support/documents/gobl.go) · [Edit](../../../../../resources/js/features/invoices/components/lines-editor.tsx) · [Browser line type](../../../../../resources/js/types/documents.ts)

## Formula and rounding

Use the header when a line has no explicit flag. On a taxable invoice an explicit false flag with zero tax sets outside_vat. Omit the VAT category for this item on export. Reject a taxable item on a non-taxable document, invalid Boolean text and contradictory nonzero line tax on an outside item of a mixed invoice. A missing percentage defaults to zero. Suppress the percentage on a non-tax document with absent or zero line tax. Unit C62 becomes an empty label.

## Expected calculation and worked example

When VATApplicable is false and line tax is zero, a supplied 21% becomes 0%. Unit C62 becomes blank.

## Edge cases

On a wholly non-tax document the existing prefill keeps a supplied nonzero line tax for manual reconciliation. For mixed documents, 3 × 450 at 21% plus 90 outside VAT gives 1,723.50 gross and 283.50 VAT. An explicit rate edit clears the imported marker.

## Tests

[protocol_test.go line 20](../../../../../support/tax/countries/cz/isdoc/protocol_test.go#L20).

[Scenario review](../../../../../docs/calculations/document-audit.md) · 24 December 2026

[Mixed expense round trip](../../../../../tests/feature/inbox_test.go#L428) · [Schema and invalid combinations](../../../../../support/tax/countries/cz/isdoc/protocol_test.go#L26).
