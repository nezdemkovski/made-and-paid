# TAX-58 · ISDOC credit note signs

[Register](../../../README.md) · [Czechia / isdoc](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` and the working tree

## Purpose

Apply the imported document type to the direction of its quantities.

## Legal basis

**Scope** ISDOC 6.0.2

[ISDOC A.6](https://isdoc.cz/6.0.2/doc/isdoc.html) specifies positive credit note amounts for types 2 and 6, with the document type supplying the reversal.

[signOf and application](../../../../../support/tax/countries/cz/isdoc/parse.go#L153) negate quantity, total and VAT once for both credit types. A credit of 121 including VAT of 21 enters as −121 and −21. [Import scenario](../../../../../support/tax/countries/cz/isdoc/parse_test.go#L213). Malformed double-negative documents are outside this check.

An exported 23.30 credit including 3.30 VAT reimports as −23.30 including −3.30. See [czech_vat_matrix_test.go line 133](../../../../../support/documents/czech_vat_matrix_test.go#L133).

## Current implementation

[signOf](../../../../../support/tax/countries/cz/isdoc/parse.go#L173)

## Formula and rounding

Reverse the sign on imported credit notes. Other supported document types retain their sign.

## Expected calculation and worked example

A credit note with quantity 3 imports as −3, while an ordinary invoice keeps 3.

## Edge cases

Check that a negative credit-note quantity reverses to a positive quantity.

## Tests

[Scenario review](../../../document-audit.md#isdoc-602-protocol-review) · 24 December 2026

Related scenarios: [test](../../../../../support/tax/countries/cz/isdoc/parse_test.go#L213), [Import scenario](../../../../../support/tax/countries/cz/isdoc/parse_test.go#L213).
