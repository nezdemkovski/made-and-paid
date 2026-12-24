# TAX-42 · ISDOC exchange-rate units

[Register](../../../README.md) · [Czechia / isdoc](../../../tax.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Interpret quoted rates and convert local values back to document currency.

## Legal basis

**Scope** ISDOC 6.0.2

[XSD, CurrRate and RefCurrRate](https://isdoc.cz/6.0.2/doc-en/isdoc-invoice-6_0_2_xsd) describe exchange-rate quantities. The [domestic currency rule](https://isdoc.cz/6.0.2/doc/isdoc.html) requires both fields to equal 1 on domestic invoices.

[rate and value](../../../../../support/tax/countries/cz/isdoc/parse.go#L203) divide the quote by reference units and preserve the original ratio for inverse conversions. [15.5 per 100 JPY gives 0.155](../../../../../support/tax/countries/cz/isdoc/parse_test.go#L153). Treating absent or nonpositive units as 1 and storing six decimals are recovery choices. Test invalid domestic ratios separately.

For positive supplied units the [XSD currency fields](https://isdoc.cz/6.0.2/doc-en/isdoc-invoice-6_0_2_xsd) express local value for the reference quantity. A quote of 10 CZK for 3 units gives a stored rate of 3.333333, but converting 10 CZK back via the original ratio yields exactly 3. Verification covers the ratio and its inverse. The precision choice and recovery for malformed documents are outside this scope.

## Current implementation

[value](../../../../../support/tax/countries/cz/isdoc/parse.go#L203)

## Formula and rounding

ISDOC rate = quote / reference units to six decimals. Reverse conversion uses the original units and quote.

## Expected calculation and worked example

A quote of 250 CZK for 10 units gives 25 per unit. A local amount of 500 converts back to 20 units.

## Edge cases

Check a foreign line without either a usable rate or a foreign net amount.

## Tests

[Scenario review](../../../document-audit.md#isdoc-602-protocol-review) · 24 December 2026

Related scenarios: [test](../../../../../support/tax/countries/cz/isdoc/parse_test.go#L153), [15.5 per 100 JPY gives 0.155](../../../../../support/tax/countries/cz/isdoc/parse_test.go#L153).
