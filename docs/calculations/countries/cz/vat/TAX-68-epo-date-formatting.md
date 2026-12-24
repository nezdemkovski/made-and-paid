# TAX-68 · EPO date formatting

[Register](../../../README.md) · [Czechia / VAT](../../../tax.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Serialize a calendar date for XML submission.

## Legal basis

**Scope** [DPHDP3](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3), 2026

The d_poddp field takes a ten-character date. For valid ISO calendar dates the output fits the [local date pattern](../../../../../tests/feature/testdata/epo/dphdp3.xsd#L2). Verification covers valid dates in the reviewed year.

## Current implementation

[EPO serializer](../../../../../support/tax/countries/cz/vat/epo_xml.go#L81)

## Formula and rounding

For input at least ten bytes long, join bytes 8–9, 5–6 and 0–3 with dots, using zero-based inclusive offsets. Shorter strings pass through unchanged.

## Expected calculation and worked example

2026-04-15 becomes 15.04.2026. A direct serializer call produced this value in all three filings on 23 December 2026.

## Edge cases

The slice operation does not establish that the month or day exists. It ignores suffixes and performs no time-zone conversion.

## Tests

[Scenario review](../../../vat-audit.md#register-coverage) · 24 December 2026

[Related serializer scenario](../../../../../support/tax/countries/cz/vat/epo_forms_test.go#L17). The direct probe used synthetic inputs outside the permanent test suite.
