# TAX-61 · EET identifier length checks

[Register](../../../README.md) · [Czechia / eet](../../../tax.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Check that the registration unit, register and transaction number fit the EET message.

## Legal basis

**Scope** EET 2.0, published for 2027

The masks in [EET 2.0 interface 1.2b §§ 3.3.3.5–10, pp. 23–25](https://eet.gov.cz/assets/cs/cmsmedia/pro-vyvojare/EET_popis_rozhrani_v1.2b_EN.pdf#page=23) agree with the four local patterns. This checks syntax for the 2027 interface. The standard also requires uniqueness in context, which these length checks alone cannot prove.

## Current implementation

[eet.go](../../../../../support/tax/countries/cz/eet/eet.go#L31) · [eet.go](../../../../../actions/eet.go#L248)

## Formula and rounding

The taxpayer identifier contains `CZ` and 8–10 digits. The unit is 1–9 digits with no leading zero. The device and transaction number accept ASCII letters, digits, space, full stop, comma, colon, semicolon, slash, hash, hyphen and underscore. The limits are 1–20 and 1–25 respectively. [Setup](../../../../../actions/eet.go#L248) renders each invoice and tax document series using today and its maximum sequence, then checks the result.

## Expected calculation and worked example

Unit `303`, register `Kasa1` and number `#25/c-12/1A_2/2027` fit. A unit of `0303` fails even though it has only four digits.

## Edge cases

Check 25 and 26 consecutive ASCII digits as transaction numbers. A 21-character register already fails.

## Tests

[Scenario review](../../../combination-audit.md#eet-for-2027) · 24 December 2026

See [eet_test.go](../../../../../support/tax/countries/cz/eet/eet_test.go#L73) and [eet_test.go](../../../../../tests/feature/eet_test.go#L173) for related scenarios. The worked example and edge case are independent checks.
