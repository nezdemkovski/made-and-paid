# ACT-45 · VAT workbook zero handling

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Preserve the distinction between an absent field and a reported zero.

## Legal basis

**Scope** Czech transactions, December 2026

[VAT Act § 100(1)](https://www.zakonyprolidi.cz/cs/2004-235#p100) requires records sufficient to prepare VAT filings. It does not prescribe how the overview workbook displays zero. A blank document cell can represent a real zero in this export. The numeric zero retained on the return sheet is distinct from an absent value. Neither presentation proves the absence of a filing obligation.

## Current implementation

[filingAmount](../../../../actions/spreadsheets.go#L81), [vatOverviewSheet](../../../../actions/spreadsheets.go#L88)

## Formula and rounding

VAT overview XLSX leaves zero document amounts blank and rounds nonzero amounts with Money.Round. Missing deduction percentages and absent return values are blank. Present integer return values, including zero, stay numeric.

## Expected calculation and worked example

A document amount of 0 leaves a blank cell while a present return integer of 0 writes numeric zero.

## Edge cases

An absent deduction percentage remains blank.

## Tests

[VAT workbook assertions](../../../../tests/feature/vat_statements_test.go#L304) cover numeric entries on both sheets. The treatment of zero and absent cells follows the workbook helpers.
