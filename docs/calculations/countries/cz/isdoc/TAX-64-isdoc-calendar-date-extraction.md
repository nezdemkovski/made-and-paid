# TAX-64 · ISDOC calendar date extraction

[Register](../../../README.md) · [Czechia / isdoc](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` and the working tree

## Purpose

Retain the document’s issue, tax point and payment due dates.

## Legal basis

**Scope** ISDOC 6.0.2

The [ISDOC schema](https://isdoc.cz/6.0.2/doc-en/isdoc-invoice-6_0_2_xsd) uses [XML Schema dates](https://www.w3.org/TR/xmlschema-2/#date). The parser preserves 10000-01-01 and valid offsets through ±14:00, rejects invalid calendar days and arbitrary suffixes and keeps the written day. The import scope is positive civil years representable by the application. Legacy date-time input is a recovery extension.

## Current implementation

[parse.go line 290](../../../../../support/tax/countries/cz/isdoc/parse.go#L303)

## Formula and rounding

Trim whitespace and require a complete date with an optional zone or a supported timestamp. Check the calendar components without converting the day to UTC. Return no date if the value cannot be parsed.

## Expected calculation and worked example

`2026-11-28T10:00:00` produces 28 November 2026. `2026-02-29` produces no date.

## Edge cases

An invalid suffix, a timezone beyond ±14:00 or a non-leap 29 February returns no date.

## Tests

[protocol_test.go line 68](../../../../../support/tax/countries/cz/isdoc/protocol_test.go#L77), [parse_test.go line 112](../../../../../support/tax/countries/cz/isdoc/parse_test.go#L112).

[Scenario review](../../../../../docs/calculations/document-audit.md) · 24 December 2026
