# TAX-54 · EET expiry warning

[Register](../../../README.md) · [Czechia / eet](../../../tax.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 27 December 2026

## Purpose

Warn the owner when renewal fails or the remaining lifetime reaches the warning threshold.

## Legal basis

**Scope** EET 2.0, published for 2027

[CA EET v2, p. 5](https://eet.gov.cz/assets/cs/cmsmedia/pro-vyvojare/CAEET_postupy_zadost_certifikat_v2.pdf#page=5) recommends a renewal window. It does not prescribe this warning threshold.

`WarnOwner` creates a task and initiates a warning once when 20 days or fewer remain or a renewal failure has been recorded. Exactly 20 days qualifies. Delivery is a separate outcome.

## Current implementation

[Warning eligibility and owner notification](../../../../../actions/eet_renewal.go)

## Formula and rounding

Warn at 20 days or less until expiry or after renewal failure.

## Expected calculation and worked example

With no previous warning, on 1 June at noon an expiry on 21 June at noon meets the 20-day threshold.

## Edge cases

Check a second evaluation of an already warned certificate.

## Tests

The [EET tests](../../../../../tests/feature/eet_test.go) cover the 20-day boundary and verify that replay preserves the company’s existing task and warning.
