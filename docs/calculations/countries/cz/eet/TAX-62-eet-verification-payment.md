# TAX-62 · EET verification payment

[Register](../../../README.md) · [Czechia / eet](../../../tax.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Exercise the configured certificate and endpoint with a verification message.

## Legal basis

**Scope** EET 2.0, published for 2027

[EET 2.0 interface 1.2b § 3.3.3.4](https://eet.gov.cz/assets/cs/cmsmedia/pro-vyvojare/EET_popis_rozhrani_v1.2b_EN.pdf#page=23) distinguishes verification mode from operational delivery by a true verification flag. The [sender](../../../../../support/eet/eet.go#L135) requests verification for this message. The sample amount and number are product choices. This review covers the requested mode for 2027, not acceptance by a live service.

## Current implementation

[eet.go](../../../../../actions/eet.go#L271) · [eet.go](../../../../../actions/eet.go#L40)

## Formula and rounding

Use number `1`, amount 1 CZK and the current time. Set verification true and select production when the effective playground flag is false. [Saving settings](../../../../../actions/eet.go#L160) clears an unavailable playground choice.

## Expected calculation and worked example

Selecting playground where it is unavailable sends a 1 CZK verification request to production with verification still enabled.

## Edge cases

A refused verification must leave the installation unconfigured on first setup.

## Tests

[Scenario review](../../../combination-audit.md#eet-for-2027) · 24 December 2026

See [eet_test.go](../../../../../tests/feature/eet_test.go#L93) for related scenarios. The worked example and edge case are independent checks.
