# TAX-73 · Control statement row numbering

[Register](../../../README.md)

**Verification status** Verified

**Last verified** 24 December 2026 against the published file format

**Code reviewed** 24 December 2026 after the export boundary review

## Purpose

Keep the sort order of individual supplies inside each DPHKH1 section.

## Legal basis

[DPHKH1 field definitions](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHKH1) and the [schema for A1](../../../../../tests/feature/testdata/epo/dphkh1.xsd#L482) and [A4](../../../../../tests/feature/testdata/epo/dphkh1.xsd#L875) limit the optional c_radku to six digits in A1, A2 and B1 and nine in A4 and B2.

## Current implementation

[epo_row_number.go](../../../../../support/tax/countries/cz/vat/epo_row_number.go) · [epo.go](../../../../../support/tax/countries/cz/vat/epo.go) · [epo_forms.go](../../../../../support/tax/countries/cz/vat/epo_forms.go) · [epo_xml.go](../../../../../support/tax/countries/cz/vat/epo_xml.go)

## Formula and rounding

Restart the index in each section. Emit c_radku as index + 1 through 999,999 in A1, A2 and B1 and through 999,999,999 in A4 and B2. Beyond that point, return the internal zero sentinel, which the XML writer omits. Keep the row and its document identifier. A5 and B3 are aggregates without this ordinal.

## Expected calculation and worked example

Two A1 entries followed by one B2 entry have numbers 1, 2 and 1. The millionth A1 row omits c_radku. The millionth A4 row still carries 1000000.

## Edge cases

The ordinal never wraps. Each section retains its own input sequence. This check covers the optional field width only. It does not certify the number of records a remote filing service can process.

## Tests

[Ordinal boundaries](../../../../../support/tax/countries/cz/vat/epo_row_number_test.go) cover the last numbered and first unnumbered positions. [Ordinary XML](../../../../../support/tax/countries/cz/vat/epo_forms_test.go) checks the first row in multiple sections. A local probe offset the indices of a small export and validated the result against the [DPHKH1 schema](../../../../../tests/feature/testdata/epo/dphkh1.xsd). No filing was submitted.
