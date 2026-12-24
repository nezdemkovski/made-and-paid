# SUP-31 · VAT number normalization

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Prepare a tax identifier for registry validation.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[vatno.go](../../../../support/registries/vatno.go#L20), [CheckVIES](../../../../support/registries/vies.go#L32)

## Formula and rounding

Normalize VAT numbers by trimming, removing spaces, periods and hyphens and uppercasing. Prepend the supplied country only if no two-letter prefix exists. Reject empty parsed codes and map the VIES country through the tax regime when available.

## Expected calculation and worked example

For a Czech party, the digits 255 966-41 produce CZ25596641 before identity validation.

## Edge cases

Check that an existing two-letter prefix is preserved when the party country differs.

## Tests

Related workflow: [registries_test.go](../../../../tests/feature/registries_test.go#L122). Coverage of the exact example and boundary above has not been established.
