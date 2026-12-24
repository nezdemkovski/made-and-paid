# TAX-69 · EPO address fields

[Register](../../../README.md) · [Czechia / VAT](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 after the filing corrections · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Split the street and house numbers into the filing fields.

## Legal basis

**Scope** [DPHDP3](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3), 2026

Věta P allows 38 characters for ulice, six digits for c_pop and four characters for c_orient. The exporter checks the split fields before writing XML.

## Current implementation

[EPO serializer](../../../../../support/tax/countries/cz/vat/epo_taxpayer.go#L68)

## Formula and rounding

Trim outer whitespace. Capture a street followed by whitespace and digits, optionally followed by a slash and word characters. With no match, keep the full input as street.

## Expected calculation and worked example

Dlouhá 12/3 gives Dlouhá, 12 and 3. Dlouhá 12/12345 exceeds the four-character orientation limit and blocks XML without truncating the address.

## Edge cases

The width check cannot establish address validity. Unmatched suffixes remain part of the street and count toward its limit.

## Tests

[Scenario review](../../../vat-audit.md#register-coverage) · 24 December 2026

[Address parsing](../../../../../support/tax/countries/cz/vat/epo_taxpayer_test.go#L8) and [maximum lengths on all three forms](../../../../../support/tax/countries/cz/vat/epo_taxpayer_test.go#L63).
