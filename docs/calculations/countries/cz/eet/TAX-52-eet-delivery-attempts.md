# TAX-52 · EET delivery attempts

[Register](../../../README.md) · [Czechia / eet](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026 · [Scenario corrections](../../../reviews.md#scenario-corrections)

## Purpose

Count delivery attempts and identify retries.

## Legal basis

**Scope** EET 2.0, published for 2027

[Interface § 3.3.3.3](https://eet.gov.cz/assets/cs/cmsmedia/pro-vyvojare/EET_popis_rozhrani_v1.2b_EN.pdf#page=23) distinguishes first and repeated transmissions. [§§ 19–20](https://www.zakonyprolidi.cz/cs/2026-180#p19) require a timeout of at least two seconds and, after a timeout, transmission promptly after recovery and within 48 hours of the sale.

This review covers first transmission identification. Recovery deadlines depend on queue operation.

## Current implementation

[sendEetSale](../../../../../actions/eet.go#L509) · [eet.go](../../../../../support/eet/eet.go)

## Formula and rounding

Count each attempt for diagnostics. Set the repeated-transmission flag only if a previous attempt for this sale, environment and event instant has a request.

## Expected calculation and worked example

An expired certificate stops local preparation. The first signed request after replacement is a first transmission. A timeout after sending causes a resend.

## Edge cases

A corrected rejected sale starts again. Retain prior attempts for investigation.

## Tests

[eet_test.go](../../../../../tests/feature/eet_test.go)
