# DE-01 · German seller tax identifiers

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026

## Purpose

Decide whether a German supplier has supplied one of the two supported domestic tax identifiers.

## Legal basis

[UStG § 14(4) no. 2](https://www.gesetze-im-internet.de/ustg_1980/__14.html) accepts either a tax office Steuernummer or a federal VAT ID for an ordinary domestic invoice. [UStDV § 34a no. 2](https://www.gesetze-im-internet.de/ustdv_1980/__34a.html) also accepts either for a domestic small business. This review covers these two alternatives on 2026 domestic invoices. A separate Kleinunternehmer identification number is also legally possible under § 34a and falls outside the supported identifiers.

## Current implementation

[accounts.go](../../../../../actions/accounts.go) · [company_settings.go](../../../../../actions/company_settings.go) · [vat_numbers.go](../../../../../actions/vat_numbers.go) · [accounts.go](../../../../../handlers/accounts/accounts.go) · [identities.go](../../../../../support/tax/country/identities.go) · [de.go](../../../../../support/tax/countries/de/de.go) · [new-account-form.tsx](../../../../../resources/js/features/auth/components/new-account-form.tsx) · [Company.tsx](../../../../../resources/js/pages/Settings/Company.tsx) · [billing-address.tsx](../../../../../resources/js/features/settings/components/billing-address.tsx)

## Formula and rounding

Read the tax-scoped identity type from the supplier country. The missing-number flag is true when the type exists, its code is empty and the VAT ID is blank. Validate a supplied VAT ID independently of VAT collection for a company with the small-business capability. No monetary rounding applies.

## Expected calculation and worked example

A German small business with VAT ID `DE111111125` and no Steuernummer keeps its VAT ID after saving. Its invoice still carries the exemption. A trade register entry on its own leaves the missing-number flag set.

## Edge cases

The presence check does not establish ownership. Invalid VAT IDs fail validation. A malformed Steuernummer is a separate GOBL issue error. A nonpayer outside the small-business capability keeps the existing VAT ID clearing behaviour. See [DE-02](DE-02-issue-warning-and-export-refusal.md) for missing identifiers.

## Tests

[einvoices_test.go](../../../../../tests/feature/einvoices_test.go) · [accounts_test.go](../../../../../tests/feature/accounts_test.go) · [germany_test.go](../../../../../support/documents/germany_test.go) · [de_test.go](../../../../../support/tax/countries/de/de_test.go)
