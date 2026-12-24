# TAX-40 · Invoice conversion into local currency

[Register](../../../README.md) · [Czechia / currency](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` and the working tree

## Purpose

Convert bases by rate and calculate local VAT from each converted base.

## Legal basis

**Scope** Czech VAT, December 2026 review including historical examples where stated

[VAT Act, 2026 wording](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101), §§ 4(8), 29(1)(l), 37(a–b). A net price is converted before multiplying by the VAT rate. For an agreed gross price, convert the inclusive amount and subtract the amount divided by the applicable coefficient. A fixed EUR 1.00 gross at 25 and 21% gives CZK 25.00 including 4.34 tax. Converting the rounded EUR 0.83 base previously gave 25.11 including 4.36. The regression checks both the calculation and ISDOC. The exchange rate is supplied. This check covers the Czech calculation with the selected quote.

## Current implementation

[localcurrency.go line 69](../../../../../support/tax/countries/cz/localcurrency/localcurrency.go#L69), [localcurrency.go line 143](../../../../../support/tax/countries/cz/localcurrency/localcurrency.go#L143)

## Formula and rounding

For a net group multiply the converted base by the rate. For a gross group convert base plus tax, then round gross × rate / (1 + rate) once and subtract that tax to recover the base. Convert any uncovered base and payment adjustment separately.

## Expected calculation and worked example

A EUR 100 base at 25 CZK per euro becomes 2,500 CZK. With 21% VAT and no rounding adjustment the local payable is 3,025.

## Edge cases

Check an uncovered untaxed remainder and a separate rounding adjustment.

## Tests

[czech_vat_regression_test.go line 68](../../../../../support/documents/czech_vat_regression_test.go#L68), [czech_vat_regression_test.go line 140](../../../../../support/documents/czech_vat_regression_test.go#L140), [localcurrency_test.go line 35](../../../../../support/tax/countries/cz/localcurrency/localcurrency_test.go#L35).

[Scenario review](../../../../../docs/calculations/document-audit.md) · 24 December 2026
