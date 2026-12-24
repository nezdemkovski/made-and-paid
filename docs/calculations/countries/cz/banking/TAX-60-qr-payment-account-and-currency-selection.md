# TAX-60 · QR payment account and currency selection

[Register](../../../README.md) · [Czechia / banking](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026 · [Scenario corrections](../../../reviews.md#scenario-corrections)

## Purpose

Choose the destination account and payment type for a supported QR code.

## Legal basis

**Scope** QR Platba SPD 1.0, December 2026

[QR Platba SPD 1.0, ACC, CC and PT](https://qr-platba.cz/pro-vyvojare/specifikace-formatu/) requires an IBAN and permits a BIC after a plus sign, with a combined field limit of 46 characters. The currency code has three uppercase letters. `IP` requests an instant payment where available. Supporting only CZK and EUR is a product decision.

[ČNB Decree 169/2011](https://www.cnb.cz/export/sites/cnb/cs/legislativa/.galleries/vyhlasky/vyhlaska_169_2011.pdf#page=3) gives the domestic account checks.

## Current implementation

[spayd.go](../../../../../support/tax/countries/cz/spayd/spayd.go#L46) · [accounts.go](../../../../../support/tax/countries/cz/spayd/accounts.go)

## Formula and rounding

Accept CZK and EUR. Validate a supplied compact IBAN or derive one from a validated Czech account. Validate an optional BIC and limit the combined ACC value to 46 characters. Request instant payment.

## Expected calculation and worked example

19-2000145399/0800 yields CZ6508000000192000145399. The checksum for 12/0100 fails and no code is returned.

## Edge cases

An invalid supplied IBAN stops encoding. An account checksum cannot establish ownership or bank acceptance.

## Tests

[payment_validation_test.go](../../../../../support/tax/countries/cz/spayd/payment_validation_test.go) · [spayd_test.go](../../../../../support/tax/countries/cz/spayd/spayd_test.go) · [qr_test.go](../../../../../support/documents/qr_test.go)
