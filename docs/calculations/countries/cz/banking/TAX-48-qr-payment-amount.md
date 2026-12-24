# TAX-48 · QR payment amount

[Register](../../../README.md) · [Czechia / banking](../../../tax.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Fit the formatted amount within the SPAYD field limit.

## Legal basis

**Scope** December 2026 review

[QR Platba, AM field](https://qr-platba.cz/pro-vyvojare/specifikace-formatu/), SPD 1.0, checked December 2026. Optional amount, at most ten characters and two decimal places.

[Encode](../../../../../support/tax/countries/cz/spayd/spayd.go#L46) formats two places with a dot. [Boundary cases](../../../../../support/tax/countries/cz/spayd/spayd_test.go#L52) include 9999999.99 and omit AM for 10000000.00. The payer must then supply the amount. This check does not establish bank support for EUR instant payments.

## Current implementation

[Encode](../../../../../support/tax/countries/cz/spayd/spayd.go#L46)

## Formula and rounding

Format the QR amount with two decimals. Omit the field if it exceeds ten characters.

## Expected calculation and worked example

For a valid CZK payment, 1,308.6 produces the field AM:1308.60.

## Edge cases

Compare 9,999,999.99 with 10,000,000.00, where the larger field is omitted.

## Tests

[Scenario review](../../../combination-audit.md#currency-invoice-classification-and-payment-codes) · 24 December 2026

Related scenarios: [test](../../../../../support/tax/countries/cz/spayd/spayd_test.go#L32), [Boundary cases](../../../../../support/tax/countries/cz/spayd/spayd_test.go#L52).
