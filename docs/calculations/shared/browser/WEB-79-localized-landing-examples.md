# WEB-79 · Localized landing examples

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show illustrative amounts in the selected landing currency.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[price.ts:4](../../../../resources/js/features/home/price.ts#L4), [illustration.tsx:61](../../../../resources/js/features/home/illustration.tsx#L61)

## Formula and rounding

Landing samples multiply euros by the localized perEuro constant, then format the configured currency with zero fractional digits. The receipt uses the raw converted 2,400 sample, with narrower digit wheels above four characters. These are illustrative values.

## Expected calculation and worked example

The Czech sample converts 2,400 euros at 25 to 60,000 CZK, using five receipt digits.

## Edge cases

Check a four-digit sample before switching to narrower wheels.

## Tests

Related workflow: [home.spec.ts](../../../../tests/e2e/tests/home.spec.ts). Coverage of the exact example and boundary above has not been established.
