# TAX-40 · Invoice conversion into local currency

[Register](../../../README.md) · [Czechia / currency](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` and the working tree

## Purpose

Convert bases by rate and calculate local VAT from each converted base.

## Legal basis

**Scope** Czech VAT, December 2026 review including historical examples where stated

[VAT Act, 2026 wording](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101), §§ 4(8), 29(1)(l), 37(a–b). A net price is converted before multiplying by the VAT rate. For an agreed gross price, convert the inclusive amount and subtract the amount divided by the applicable coefficient. A fixed EUR 1.00 gross at 25 and 21% gives CZK 25.00 including 4.34 tax. Converting the rounded EUR 0.83 base previously gave 25.11 including 4.36. The regression checks both the calculation and ISDOC. The exchange rate is supplied. This check covers the Czech calculation with the selected quote. Assigning the rounding difference to successive lines is a presentation convention.

## Current implementation

[localcurrency.go line 69](../../../../../support/tax/countries/cz/localcurrency/localcurrency.go#L69), [Included VAT](../../../../../support/tax/decimal/decimal.go), [running gross](../../../../../support/tax/documents/lines.go) and [ISDOC amounts](../../../../../support/tax/countries/cz/isdoc/isdoc.go)

## Formula and rounding

For a net group multiply the converted base by the rate. For a gross group convert base plus tax, then round gross × rate / (1 + rate) once and subtract that tax to recover the base. Convert any uncovered base and payment adjustment separately.

For foreign gross lines the ISDOC writer converts each running group total with GOBL. The change since the preceding amount gives the local gross. Extract included tax using GOBL on the converted group and allocate the change to this line.

## Expected calculation and worked example

Two EUR 0.14 gross lines at 12% and a rate of 25 give CZK 7.00 including 0.75 VAT. The XML assigns 0.38 and 0.37 to the lines.

A EUR 100 base at 25 CZK per euro becomes 2,500 CZK. With 21% VAT and no rounding adjustment the local payable is 3,025.

## Edge cases

Check an uncovered untaxed remainder and a separate rounding adjustment.

## Tests

[Foreign gross line allocation](../../../../../support/documents/czech_vat_regression_test.go)

[czech_vat_regression_test.go line 116](../../../../../support/documents/czech_vat_regression_test.go#L116), [czech_vat_regression_test.go line 200](../../../../../support/documents/czech_vat_regression_test.go#L200), [localcurrency_test.go line 35](../../../../../support/tax/countries/cz/localcurrency/localcurrency_test.go#L35).

[Scenario review](../../../../../docs/calculations/document-audit.md) · 24 December 2026
