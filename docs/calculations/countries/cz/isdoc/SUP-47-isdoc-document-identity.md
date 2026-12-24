# SUP-47 · ISDOC document identity

[Register](../../../README.md) · [Czechia / isdoc](../../../support.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` and the working tree

## Purpose

Keep repeat exports tied to the same invoice identity.

## Legal basis

**Scope** ISDOC 6.0.2

[ISDOC 6.0.2](https://isdoc.cz/6.0.2/doc/isdoc.html) A.7 requires a unique identifier. The [ISDOC schema](https://isdoc.cz/6.0.2/doc-en/isdoc-invoice-6_0_2_xsd) constrains its layout. Two same-name suppliers with registration numbers 12345679 and 87654326 now receive distinct fallback identifiers. Ordinary invoice and expense exports supply document IDs. An unidentified direct caller must retain and supply an ID to obtain the same UUID on another export.

## Current implementation

[isdoc.go line 193](../../../../../support/tax/countries/cz/isdoc/isdoc.go#L193), [country.go line 226](../../../../../support/tax/country/country.go#L254)

## Formula and rounding

Prefer the supplied UUID, then the invoice UUID. Otherwise derive a version 5 UUID from issuer tax identity or legal registration, date and document code. With no stable issuer identifier or no code, generate a fresh version 4 UUID. Write uppercase.

## Expected calculation and worked example

With export UUID 123e4567-e89b-12d3-a456-426614174000, the XML contains 123E4567-E89B-12D3-A456-426614174000 even if the invoice has another UUID.

## Edge cases

Check repeat exports when both UUID inputs are zero and the supplier has no tax ID.

## Tests

[protocol_test.go line 34](../../../../../support/tax/countries/cz/isdoc/protocol_test.go#L34), [invoice_test.go line 224](../../../../../support/tax/countries/cz/isdoc/invoice_test.go#L224).

[Scenario review](../../../../../docs/calculations/document-audit.md) · 24 December 2026
