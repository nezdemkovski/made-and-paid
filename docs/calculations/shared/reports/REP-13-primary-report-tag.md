# REP-13 · Primary report tag

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Attribute each entry to one tag without counting it twice.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[tagColumn](../../../../support/reportquery/ledger.go#L39)

## Formula and rounding

Group each document under its first tag by position then ID. A requested tag takes priority if present. Untagged documents have a separate group.

## Expected calculation and worked example

A 500 invoice tagged Design first and Hosting second gives 500 to Design by default and 500 to Hosting when Hosting is requested.

## Edge cases

Check two tags with the same position and an untagged document.

## Tests

Related suite examples: [year-on-year comparisons](../../../../tests/feature/reports_test.go#L212), [goals](../../../../tests/feature/reports_test.go#L351), [MCP](../../../../tests/feature/mcp_reports_test.go#L11).
