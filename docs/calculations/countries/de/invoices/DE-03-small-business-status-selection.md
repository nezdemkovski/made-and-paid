# DE-03 · Small business status selection

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Record which German issuers request the small-business exemption on invoices.

## Legal basis

For established domestic businesses in 2026, [UStG § 19(1)–(3)](https://www.gesetze-im-internet.de/ustg_1980/__19.html) sets inclusive turnover limits of €25,000 in the previous calendar year and €100,000 in the current calendar year. Use consideration received subject to statutory exclusions, including excluded fixed-asset disposals. An opt-out binds the business for at least five calendar years. [BMF guidance, section 19.1(2) and (3)](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Umsatzsteuer/Umsatzsteuer-Anwendungserlass/2025-03-18-sonderregelung-kleinunternehmer.pdf?__blob=publicationFile&v=3) explains the crossing transaction and the €25,000 start-year limit.

## Current implementation

[accounts.go](../../../../../actions/accounts.go) · [capabilities.go](../../../../../actions/capabilities.go) · [documents.go](../../../../../actions/documents.go) · [document.go](../../../../../models/document.go) · [de.go](../../../../../support/tax/countries/de/de.go) · [new-account-form.tsx](../../../../../resources/js/features/auth/components/new-account-form.tsx) · [Company.tsx](../../../../../resources/js/pages/Settings/Company.tsx)

## Formula and rounding

A nonpayer mode plus the issuer's small-business capability sets the supplier snapshot flag. The default nonpayer mode can set this flag even before a user changes settings. The application does not compute statutory turnover or check a waiver. The seller must review the mode before issue. No rounding applies to this decision.

## Expected calculation and worked example

For an established business at €25,000 prior turnover and €99,900 current turnover, a further qualifying €100 reaches the limit. A subsequent €1 supply crosses it and is outside the exemption. The application does not change mode automatically. This is a statutory illustration, not an automated threshold test.

## Edge cases

An EU-wide cross-border scheme and intra-Community supplies of new vehicles require separate review under § 19(4)–(6). A VAT ID alone does not switch the issuer to charging VAT.

## Tests

[accounts_test.go](../../../../../tests/feature/accounts_test.go) · [einvoices_test.go](../../../../../tests/feature/einvoices_test.go)
