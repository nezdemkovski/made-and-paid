# SUP-49 · ISDOC credit note signs

[Register](../../../README.md) · [Czechia / isdoc](../../../support.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` and the working tree

## Purpose

Express a negative credit total consistently in exported line and summary fields.

## Legal basis

**Scope** ISDOC 6.0.2

[ISDOC A.6](https://isdoc.cz/6.0.2/doc/isdoc.html) describes positive credit amounts for document types 2 and 6. For an ordinary type 2 credit of −1,210 CZK the writer emits +1,210 by reversing a negative price or a negative quantity, while retaining the credit document type. This verifies the sign of a single negative-total type 2 credit. It excludes mixed-sign allocations and separate type 6 document support.

See [TAX-44](TAX-44-isdoc-advance-allocation.md).

The type 2 round trip restores the original −23.30 gross and −3.30 tax. See [czech_vat_matrix_test.go line 133](../../../../../support/documents/czech_vat_matrix_test.go#L133).

## Current implementation

[isdoc.go](../../../../../support/tax/countries/cz/isdoc/isdoc.go#L183), [isdoc.go](../../../../../support/tax/countries/cz/isdoc/isdoc.go#L287), [amounts.go](../../../../../support/tax/countries/cz/isdoc/amounts.go#L54)

## Formula and rounding

Reverse export signs only for credit notes with negative tax-inclusive totals. Negate both unit prices when net price is negative, otherwise negate quantity. Negate paired amounts in both currencies. Local line tax is converted gross minus converted net, with the same reversal.

## Expected calculation and worked example

A credit line of two units at −500 net and 21% VAT exports quantity 2, unit price 500 and gross 1,210.

## Edge cases

Check a positive collection fee that reduces the overall refund.

## Tests

[Scenario review](../../../document-audit.md#isdoc-602-protocol-review) · 24 December 2026

Related scenarios: [test](../../../../../support/tax/countries/cz/isdoc/invoice_test.go#L242).
