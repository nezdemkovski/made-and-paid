# OPS-38 · Worksheet title length

[Register](../../README.md) · [Request and storage limits](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Prepare an exported worksheet title before writing the workbook XML.

## Legal basis

This is an application rule.

## Current implementation

[spreadsheet.go](../../../../support/spreadsheet/spreadsheet.go)

## Formula and rounding

Remove square brackets, colon, asterisk, question mark, slash and backslash. Keep the first 31 Unicode code points of what remains. Escape the result when writing the XML.

## Expected calculation and worked example

A slash followed by 31 letters yields all 31 letters. A further letter is truncated.

## Edge cases

The limit counts code points, so a Czech character can occupy more than one byte. This helper does not resolve duplicate names after truncation.

## Tests

[spreadsheet_test.go](../../../../support/spreadsheet/spreadsheet_test.go)

TestXlsxHasASheetPerTabWithNumbersAsNumbers covers workbook construction. It does not isolate a collision between long names.
