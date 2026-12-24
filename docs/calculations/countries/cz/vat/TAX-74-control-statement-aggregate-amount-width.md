# TAX-74 · Control statement aggregate amount width

[Register](../../../README.md)

**Verification status** Verified

**Last verified** 24 December 2026 against the published file format

**Code reviewed** 24 December 2026 after the export boundary review

## Purpose

Reject control statements whose exported bases, VAT amounts or control totals exceed their field widths.

## Legal basis

The [DPHKH1 A5 description](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHKH1) specifies 14 integer places and two decimal places for zakl_dane1. The [local XSD](../../../../../tests/feature/testdata/epo/dphkh1.xsd#L1033) separately constrains totalDigits to 17 and fractionDigits to two. The same description allows 16 integer places and two decimals for section C. A schema pass alone cannot establish compliance with the narrower integer widths.

## Current implementation

[epo_control_amounts.go](../../../../../support/tax/countries/cz/vat/epo_control_amounts.go) · [epo.go](../../../../../support/tax/countries/cz/vat/epo.go) · [epo_forms.go](../../../../../support/tax/countries/cz/vat/epo_forms.go) · [epo_xml.go](../../../../../support/tax/countries/cz/vat/epo_xml.go) · [control_statement.go](../../../../../support/tax/countries/cz/vat/control_statement.go)

## Formula and rounding

After grouping, validate A1 bases and every base and VAT band in A2, A4, A5, B1, B2 and B3. Reduce excess fractional precision to hundredths with GOBL, rounding ties away from zero. Require a magnitude below 10¹⁴ CZK in those fields and below 10¹⁶ CZK in the exported section C totals. Reject the entire export with a filing.amount error before serializing any XML if a field fails. [TAX-56](TAX-56-epo-monetary-field-formatting.md) describes zero handling.

## Expected calculation and worked example

For 100 domestic sales without a customer VAT number, each with a standard-rate base of 999,999,999,999.99 CZK, A5 totals 99,999,999,999,999.00. Adding 0.99 still fits. Adding 1.00 instead reaches 100,000,000,000,000.00 and blocks the export.

## Edge cases

A negative amount has the same magnitude limit. A value of 99,999,999,999,999.995 rounds across the boundary. The control totals have two more integer places than the bands. The guard checks the actual exported fields, so a valid large section C total need not fit a single band.

## Tests

[Grouped export and signed boundaries](../../../../../support/tax/countries/cz/vat/epo_control_amounts_test.go) exercise the aggregate threshold, all detail groups and the wider control fields. [Feature tests](../../../../../tests/feature/vat_schemas_test.go) cover ordinary downloads. Before the guard, local XSD validation accepted an A5 base of 100000000000000.01 and rejected 1000000000000000.01. Both exceed the published integer width.
