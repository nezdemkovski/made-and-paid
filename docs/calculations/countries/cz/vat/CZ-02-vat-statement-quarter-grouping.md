# CZ-02 · VAT statement quarter grouping

[Register](../../../README.md) · [Czechia / vat](../../../cz.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Place each monthly or quarterly statement under its quarter heading.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Server grouping](../../../../../actions/vat_statements.go) · [Statement list](../../../../../resources/js/pages/VatStatements/Index.tsx#L126)

## Formula and rounding

The server constructs each group from the three month codes followed by the quarterly code and supplies group_quarter on all four summaries. The browser matches that field to the heading.

## Expected calculation and worked example

April, May, June and their combined quarterly statement all carry group_quarter = 2.

## Edge cases

A monthly filing keeps its own month and a null filing quarter. The heading never changes the filing period.

## Tests

[VAT period boundaries](../../../../../tests/feature/vat_statements_test.go#L194) exercise the underlying quarterly data. [The statements workflow](../../../../../tests/e2e/tests/vat-statements.spec.ts#L141) covers the filing screen. The HTTP test checks the March to April transition and the final quarter.
