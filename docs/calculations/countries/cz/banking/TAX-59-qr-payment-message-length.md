# TAX-59 · QR payment message length

[Register](../../../README.md) · [Czechia / banking](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026 · [Scenario corrections](../../../reviews.md#scenario-corrections)

## Purpose

Fit the recipient message in a single QR payment field.

## Legal basis

**Scope** QR Platba SPD 1.0, December 2026

[QR Platba SPD 1.0, value syntax and MSG](https://qr-platba.cz/pro-vyvojare/specifikace-formatu/) allows an optional message of at most 60 characters, excludes unescaped asterisks and forbids surrounding whitespace.

Validate the resulting field after truncation.

## Current implementation

[spayd.go](../../../../../support/tax/countries/cz/spayd/spayd.go#L74) · [spayd.go](../../../../../support/tax/countries/cz/spayd/spayd.go#L90)

## Formula and rounding

Use the supplied text or a type and number. Normalize to NFD, remove combining marks U+0300–036F and asterisks, keep 60 code points and trim outer whitespace. Omit an empty result.

## Expected calculation and worked example

59 letters followed by a space and another letter produce 59 letters.

## Edge cases

Check leading and trailing spaces and text containing only separators.

## Tests

[payment_validation_test.go](../../../../../support/tax/countries/cz/spayd/payment_validation_test.go) · [spayd_test.go](../../../../../support/tax/countries/cz/spayd/spayd_test.go)
