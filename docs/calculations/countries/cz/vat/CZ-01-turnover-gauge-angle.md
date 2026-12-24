# CZ-01 · Turnover gauge angle

[Register](../../../README.md) · [Czechia / vat](../../../cz.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Translate progress toward the first VAT threshold into a semicircular gauge.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Gauge](../../../../../resources/js/features/vat-threshold/components/vat-turnover-widget.tsx#L12)

## Formula and rounding

Product. Clamp the displayed share to 0–100 and multiply by 1.8 degrees. The gauge stops growing at the first limit.

## Expected calculation and worked example

A reported share of 75% places the needle at 75 × 1.8 = 135 degrees.

## Edge cases

Check negative and above-100 shares, which clamp to 0 and 180 degrees respectively.

## Tests

[Widget selection](../../../../../tests/e2e/tests/company-country.spec.ts#L26) checks country availability. [The turnover calculation](../../../../../tests/feature/reports_test.go#L274) supplies the value. Neither asserts the rendered angle.
