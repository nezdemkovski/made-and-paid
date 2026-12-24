# SUP-41 · EPO filer field limits

[Register](../../../README.md) · [Czechia / vat](../../../support.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 after the filing corrections · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Fit taxpayer details into the chosen filing form.

## Legal basis

**Review on 23 December 2026** · Czech rules in force in December 2026.

[DPHDP3](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3) and [DPHKH1](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHKH1) limit c_telef to 14 characters, c_ufo to three digits and dic to ten numeric characters with leading zeros preserved. The adapter checks these widths. [DPHSHV](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHSHV) omits those contact fields. All three Věta P specifications limit jmeno to 30 characters and prijmeni to 36.

[Width validation](../../../../../support/tax/countries/cz/vat/epo_taxpayer.go#L76) rejects an overlong emitted name before serialization. Width checks do not verify office membership, taxpayer registration or the legal split of a compound surname.

## Current implementation

[epo_taxpayer.go](../../../../../support/tax/countries/cz/vat/epo_taxpayer.go#L49), [filings.go](../../../../../support/tax/countries/cz/filings.go#L10), [Věta P](../../../../../support/tax/countries/cz/vat/epo_taxpayer.go#L87), [filing profile](../../../../../actions/vat_statements.go#L495)

## Formula and rounding

The filing adapter takes the final name token as surname. Tax office codes require one to three digits and VAT ID one to ten digits optionally prefixed CZ. Recap omits phone and email. Other forms compact phones longer than 14 characters and omit them if still too long. Count Unicode code points in the emitted name. A legal name allows 255, a given name 30 and a surname 36.

## Expected calculation and worked example

A return phone of +421 123 456 7890 compacts to +4211234567890. The recap omits it.

## Edge cases

Check that a phone still longer than 14 characters after compaction is omitted.

## Tests

[Scenario review](../../../vat-audit.md#register-coverage) · 24 December 2026

[Contact handling](../../../../../support/tax/countries/cz/vat/epo_taxpayer_test.go#L23), [phone boundaries](../../../../../support/tax/countries/cz/vat/epo_taxpayer_test.go#L48) and [name and address widths on all three forms](../../../../../support/tax/countries/cz/vat/epo_taxpayer_test.go#L63).
