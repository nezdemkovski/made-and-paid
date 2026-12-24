# CZ-02 · VAT statement quarter grouping

[Register](../../../README.md) · [Czechia / vat](../../../cz.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Place each monthly or quarterly statement under its quarter heading.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Statement list](../../../../../resources/js/pages/VatStatements/Index.tsx#L126)

## Formula and rounding

Product. Group statements by the supplied quarter or ceil(month / 3), defaulting to January if the month is missing.

## Expected calculation and worked example

An April statement with no explicit quarter maps to ceil(4 / 3) = 2 and appears under Q2.

## Edge cases

Check a period with no month and no quarter, which defaults to Q1.

## Tests

[VAT period boundaries](../../../../../tests/feature/vat_statements_test.go#L194) exercise the underlying quarterly data. [The statements workflow](../../../../../tests/e2e/tests/vat-statements.spec.ts#L141) covers the filing screen. Neither checks the missing-month fallback.
