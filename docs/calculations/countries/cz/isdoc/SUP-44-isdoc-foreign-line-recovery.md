# SUP-44 · ISDOC foreign line recovery

[Register](../../../README.md) · [Czechia / isdoc](../../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Recover missing foreign amounts from local net or local price.

## Legal basis

**Scope** ISDOC 6.0.2

[ISDOC § 4.1.2](https://isdoc.cz/6.0.2/doc/isdoc.html) requires the foreign companion amounts. The [XSD](https://isdoc.cz/6.0.2/doc-en/isdoc-invoice-6_0_2_xsd) defines the quote, reference units and local unit price. Inverting the quote recovers a plausible foreign value when the input is incomplete, but rounding may have lost information. The standard does not prescribe this recovery or the zero-price fallback.

See [TAX-42](TAX-42-isdoc-exchange-rate-units.md).

## Current implementation

[parse.go](../../../../../support/tax/countries/cz/isdoc/parse.go#L227)

## Formula and rounding

Without foreign net, recover it from local net × reference units / quote or convert the local unit price the same way. Reject a missing conversion in this branch. Zero quantity bypasses division. An unresolved price defaults to zero.

## Expected calculation and worked example

A local net of 12,500 CZK at 25 CZK per EUR with quantity 2 yields EUR 500 net and EUR 250 per unit.

## Edge cases

Check that a missing foreign net and unavailable conversion rate reject the import.

## Tests

Related scenarios: [test](../../../../../support/tax/countries/cz/isdoc/parse_test.go#L172).
