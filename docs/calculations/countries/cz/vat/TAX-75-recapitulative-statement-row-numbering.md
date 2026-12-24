# TAX-75 · Recapitulative statement row numbering

[Register](../../../README.md)

**Verification status** Verified

**Last verified** 24 December 2026 against the published file format

**Code reviewed** 24 December 2026 after the export boundary review

## Purpose

Keep every EU group when its display position outgrows the optional VetaR number.

## Legal basis

The [DPHSHV Věta R description](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHSHV) and [XSD](../../../../../tests/feature/testdata/epo/dphshv.xsd#L445) permit an optional two-digit c_rad. This verification covers that field only.

## Current implementation

[epo_row_number.go](../../../../../support/tax/countries/cz/vat/epo_row_number.go) · [epo.go](../../../../../support/tax/countries/cz/vat/epo.go) · [epo_forms.go](../../../../../support/tax/countries/cz/vat/epo_forms.go) · [epo_xml.go](../../../../../support/tax/countries/cz/vat/epo_xml.go) · [recapitulative.go](../../../../../support/tax/countries/cz/vat/recapitulative.go)

## Formula and rounding

For row index i, compute i + 1 after grouping. Emit c_rad for values 1 through 99. Use zero internally from 100 onward, which the XML attribute writer omits.

## Expected calculation and worked example

Groups 99, 100 and 101 produce one numbered row and two further rows with no c_rad. The country, VAT ID, code, supply count and amount still appear.

## Edge cases

The sequence does not wrap at 100. This ordinal is independent of the number of supplies within a group. See [TAX-37](TAX-37-eu-recapitulative-statement.md) for the separate questions about credits.

## Tests

[recapitulative_test.go](../../../../../support/tax/countries/cz/vat/recapitulative_test.go)

TestRecapitulativeKeepsGroupsBeyondTheTwoDigitRowNumber checks the three positions across the transition.
