# SUP-12 · Payment reference limits

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Validate payment references and provide the issuer’s matching tolerance.

## Legal basis

**Scope** Exchange standards for Czech issuers, December 2026

For the Czech variable symbol, the [QR Platba X-VS specification](https://qr-platba.cz/pro-vyvojare/specifikace-formatu/) allows an optional integer of at most ten characters. The Czech validator accepts ten digits and rejects an eleventh or a letter. Empty input represents omission. This verification covers that field only. The shared 35-character default and CZK 1.99 matching tolerance are product choices. A near match cannot establish full payment under [Civil Code § 1908](https://www.zakonyprolidi.cz/cs/2012-89#p1908).

## Current implementation

[profile.go](../../../../support/tax/country/profile.go#L46), [cz.go](../../../../support/tax/countries/cz/cz.go#L51)

## Formula and rounding

Payment reference validation counts Unicode characters and applies any country pattern. The default limit is 35. Czech references allow zero to ten digits. The Czech payment matching tolerance is 1.99 CZK, used by [BANK-07](../banking/BANK-07-account-matching-tolerance.md) and [DOC-31](../payments/DOC-31-payment-matching-tolerance.md).

## Expected calculation and worked example

A Czech reference of 1234567890 passes. Adding an eleventh digit fails. The CZK profile sets a 1.99 tolerance.

## Edge cases

Check that the general 35-character limit counts Unicode characters rather than bytes.

## Tests

[Scenario review](../../combination-audit.md#currency-invoice-classification-and-payment-codes) · 24 December 2026

Related scenarios: [test](../../../../support/tax/countries/cz/cz_test.go#L249).
