# SUP-38 · EU VAT grouping key

[Register](../../../README.md) · [Czechia / vat](../../../support.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 after the filing corrections · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Group reportable supplies by normalized country, VAT ID and supply code.

## Legal basis

**Review on 23 December 2026** · Czech rules in force in December 2026.

[DPHSHV Věta R, c_vat and k_stat](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHSHV) requires the VAT number without the country prefix, spaces, commas or dots and one row per registration and supply code. A DE registration used on two eligible services groups under DE even if one party address is in Austria. Eligibility under [VAT Act § 102](https://www.zakonyprolidi.cz/cs/2004-235#p102) still depends on the transaction. An address or a VAT prefix alone cannot establish that eligibility.

Two code 3 services with the same German registration written as DE123.456.788 and DE123456788 produce one row for 123456788. Bases 10.10 and 10.20 round once to 21.

## Current implementation

[documents.go](../../../../../support/tax/countries/cz/vat/documents.go#L131), [recapitulative.go](../../../../../support/tax/countries/cz/vat/recapitulative.go#L42), [VAT snapshot reader](../../../../../actions/vat_statements.go#L218), [recap serialization](../../../../../support/tax/countries/cz/vat/epo_forms.go#L132)

## Formula and rounding

For EU grouping uppercase the VAT ID and strip whitespace, dots and commas. Its two-letter prefix overrides the party country for the group key. Otherwise use party country or CZ. Normalize through GOBL and sort by country, ID and supply code. Location eligibility still uses the party country. Each resulting group rounds independently to whole crowns upwards.

## Expected calculation and worked example

For an eligible EU sale with VAT ID de 123456788 and code 0, the grouping key uses DE, 123456788 and 0.

## Edge cases

Check a VAT prefix different from the party country used for eligibility.

## Tests

[Scenario review](../../../vat-audit.md#register-coverage) · 24 December 2026

[VAT prefix tests](../../../../../support/tax/countries/cz/vat/documents_test.go#L24) include Greek GR and EL mapping to EL. [Punctuation and rounding](../../../../../support/tax/countries/cz/vat/recapitulative_test.go#L48) combine 600.15 and 400.15 into a single row of 1,001. Registration validity is separate from grouping.
