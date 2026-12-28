# DOC-19 · Local currency totals

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Provide local equivalents for foreign invoices and their VAT groups.

## Legal basis

**Scope** Czech VAT, December 2026 review including historical examples where stated

[VAT Act, 2026 wording](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101), §§ 4(8), 29(1)(l), 37(a–b). A net price is converted before multiplying by the VAT rate. For an agreed gross price, convert the inclusive amount and subtract the amount divided by the applicable coefficient. A fixed EUR 1.00 gross at 25 and 21% gives CZK 25.00 including 4.34 tax. Converting the rounded EUR 0.83 base previously gave 25.11 including 4.36. The regression checks both the calculation and ISDOC. The exchange rate is supplied. This check covers the Czech calculation with the selected quote.

## Current implementation

[localcurrency.go line 69](../../../../support/tax/countries/cz/localcurrency/localcurrency.go#L69), [totals.go line 95](../../../../support/documents/totals.go#L95) · [currency.go](../../../../support/tax/documents/currency.go)

## Formula and rounding

Use the country rule where available. For Czech VAT-inclusive groups, split the converted gross at currency precision. For net groups, compute VAT from the converted base. Convert rounding separately. The generic GOBL fallback converts the adjustment separately and matches VAT rows by rate metadata.

## Expected calculation and worked example

For a Czech invoice with EUR 100 net at 21% and 25 CZK per EUR, the local base is 2,500 and VAT is 525.

## Edge cases

Check that two local VAT groups in reversed order still match the correct rates.

## Tests

[czech_vat_regression_test.go line 116](../../../../support/documents/czech_vat_regression_test.go#L116), [totals_test.go line 39](../../../../support/documents/totals_test.go#L39).

[Scenario review](../../../../docs/calculations/document-audit.md) · 24 December 2026
