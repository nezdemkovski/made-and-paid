# TAX-57 · ISDOC unit price precision

[Register](../../../README.md) · [Czechia / isdoc](../../../tax.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Preserve useful unit-price digits without dropping currency precision.

## Legal basis

**Scope** ISDOC 6.0.2

[XSD, UnitPrice and AmountType](https://isdoc.cz/6.0.2/doc-en/isdoc-invoice-6_0_2_xsd). [AmountType](../../../../../support/tax/countries/cz/isdoc/testdata/isdoc-invoice-6.0.2.xsd#L1308) is decimal without a five-place constraint.

[linePrice](../../../../../support/tax/countries/cz/isdoc/isdoc.go#L71) rounds to five places and trims trailing zeroes down to the currency scale. CZK 1.23000 becomes 1.23. Check precision loss on reimport for high quantities.

## Current implementation

[linePrice](../../../../../support/tax/countries/cz/isdoc/isdoc.go#L71)

## Formula and rounding

Rescale the exported ISDOC unit price to five decimals and trim trailing zeros down to currency precision.

## Expected calculation and worked example

For CZK a unit price of 12.34000 writes 12.34 and 12.00000 writes 12.00.

## Edge cases

Check a three-decimal currency and a sixth fractional price digit.

## Tests

Related scenarios: [test](../../../../../support/tax/countries/cz/isdoc/invoice_test.go#L129).
