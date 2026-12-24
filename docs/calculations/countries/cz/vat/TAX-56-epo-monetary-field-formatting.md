# TAX-56 · EPO monetary field formatting

[Register](../../../README.md) · [Czechia / vat](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 after the filing corrections · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Prepare optional nonzero amounts for control statement XML.

## Legal basis

**Scope** 2026

[Czech VAT Act 235/2004 Sb.](https://www.zakonyprolidi.cz/cs/2004-235) · [DPHKH1, zakl_dane1, dan1 and C](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHKH1) allows two decimal places. [kc](../../../../../support/tax/countries/cz/vat/epo_xml.go#L92) emits 12.30 for 12.3 and omits zero. The required A.1 field has separate formatting.

A.1 requires zakl_dane1. A domestic reverse-charge document with offsetting bases of 1,000 and −1,000 still creates an A.1 row. The A.1 writer explicitly retains zakl_dane1="0.00" as required by the [DPHKH1 schema](../../../../../tests/feature/testdata/epo/dphkh1.xsd#L523). Whether the transaction belongs in the filing requires separate review, but once the row is emitted it must contain the field.

## Current implementation

[kc](../../../../../support/tax/countries/cz/vat/epo_xml.go#L92), [A.1 writer](../../../../../support/tax/countries/cz/vat/epo_forms.go#L94)

## Formula and rounding

Omit zero in optional band and control total fields. Format a retained A.1 base, including zero, with two decimals.

## Expected calculation and worked example

An amount of 42.5 writes 42.50 while zero omits an optional attribute.

## Edge cases

Check negative nonzero corrections retain their sign.

## Tests

[Scenario review](../../../vat-audit.md#register-coverage) · 24 December 2026

[Required zero base](../../../../../support/tax/countries/cz/vat/epo_forms_test.go#L77), [optional fields](../../../../../support/tax/countries/cz/vat/epo_xml_test.go#L8) and [ordinary statement](../../../../../tests/feature/vat_schemas_test.go#L32).
