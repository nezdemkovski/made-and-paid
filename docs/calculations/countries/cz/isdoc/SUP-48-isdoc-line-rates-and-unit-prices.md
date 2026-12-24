# SUP-48 · ISDOC line rates and unit prices

[Register](../../../README.md) · [Czechia / isdoc](../../../support.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` and the working tree

## Purpose

Express VAT percentages and tax-inclusive prices in the exchange format.

## Legal basis

**Scope** ISDOC 6.0.2

The [ISDOC schema](https://isdoc.cz/6.0.2/doc-en/isdoc-invoice-6_0_2_xsd) describes line percentages, unit prices and tax-inclusive unit prices. A synthetic 12.04% rate on 1,000 now remains 12.04% on the line and produces VAT of 120.40. This checks precision in ISDOC, without asserting that such a Czech domestic rate exists.

## Current implementation

[isdoc.go line 279](../../../../../support/tax/countries/cz/isdoc/isdoc.go#L279), [isdoc.go line 303](../../../../../support/tax/countries/cz/isdoc/isdoc.go#L303)

## Formula and rounding

Format the exact percentage without insignificant trailing zeros, defaulting to zero. Divide gross by nonzero quantity to obtain gross unit price. Foreign prices use the direct rate and five-place conversion. For gross foreign prices the local line VAT comes from converted inclusive consideration.

## Expected calculation and worked example

A gross line of 242 for quantity 2 at 21% exports 121.00 as the gross CZK unit price and 21 as the percentage.

## Edge cases

A 7.04% line must retain both fractional digits.

## Tests

[protocol_test.go line 12](../../../../../support/tax/countries/cz/isdoc/protocol_test.go#L12), [invoice_test.go line 129](../../../../../support/tax/countries/cz/isdoc/invoice_test.go#L129).

[Scenario review](../../../../../docs/calculations/document-audit.md) · 24 December 2026
