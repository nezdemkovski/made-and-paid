# MOD-05 · Historical Czech payment references

[Register](../../../README.md) · [Czechia / banking](../../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Normalize legacy payment references in Czech companies.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Migration](../../../../../database/migrations/2026_12_20_000001_keep_czech_payment_references_digits.go#L9)

## Formula and rounding

The historical Czech data migration only touches nonconforming references on contacts, invoices, expenses and recurring expense templates. Remove nondigits and keep 1–10 resulting digits, otherwise store null. Unlike [NUM-03](../../../shared/numbering/NUM-03-automatic-payment-reference.md) it never takes the last ten of a longer number.

## Expected calculation and worked example

AB-0012 becomes 0012 after the migration.

## Edge cases

Eleven surviving digits yield null instead of truncation.

## Tests

[Czech reference migration](../../../../../tests/feature/country_boundaries_test.go#L129) checks separators, a leading zero, eleven digits, letters and the empty string. The same German references remain unchanged.
