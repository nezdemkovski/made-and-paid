# SUP-46 · ISDOC export currency fields

[Register](../../../README.md) · [Czechia / isdoc](../../../support.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` and the working tree

## Purpose

Identify taxable documents and write the exchange rate used for export.

## Legal basis

**Scope** ISDOC 6.0.2

[ISDOC 6.0.2](https://isdoc.cz/6.0.2/doc/isdoc.html) §§ 4.1.2–5 require a domestic quote and reference quantity of one and distinct foreign currency codes. If the invoice is outside VAT, each line needs an explicit false flag. The writer emits the flag for every line without a VAT category. The [ISDOC schema](https://isdoc.cz/6.0.2/doc-en/isdoc-invoice-6_0_2_xsd) makes this field optional in general.

## Current implementation

[isdoc.go line 216](../../../../../support/tax/countries/cz/isdoc/isdoc.go#L216), [isdoc.go line 227](../../../../../support/tax/countries/cz/isdoc/isdoc.go#L227), [isdoc.go line 326](../../../../../support/tax/countries/cz/isdoc/isdoc.go#L326)

## Formula and rounding

Set the document flag when any line has a VAT category. Write false on lines without that category. Use the regime currency or fall back to document currency. The reference quantity is one. A foreign invoice uses the matching direct quote.

## Expected calculation and worked example

A EUR invoice under a CZK regime with a direct rate of 25 and a VAT line emits CurrRate 25, RefCurrRate 1 and VATApplicable true.

## Edge cases

Check that a domestic invoice emits both rates as 1 and no foreign code.

## Tests

[protocol_test.go line 12](../../../../../support/tax/countries/cz/isdoc/protocol_test.go#L12), [invoice_test.go line 283](../../../../../support/tax/countries/cz/isdoc/invoice_test.go#L283).

[Scenario review](../../../../../docs/calculations/document-audit.md) · 24 December 2026
