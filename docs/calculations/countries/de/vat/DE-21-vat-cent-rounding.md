# DE-21 · VAT cent rounding

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026

## Purpose

Preserve the half-cent boundary on positive EUR amounts.

## Legal basis

[UStG § 14](https://www.gesetze-im-internet.de/ustg_1980/__14.html)(4) no. 8 and [BMF UStAE 14.5(20)](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Umsatzsteuer/Umsatzsteuer-Anwendungserlass/Umsatzsteuer-Anwendungserlass-31-12-2025.pdf?__blob=publicationFile&v=3#page=577) address the tax amount and cent rounding. Scope covers a single positive taxable supply invoiced in EUR in December 2026.

## Current implementation

[gobl.go](../../../../../support/documents/gobl.go) · [documents.go](../../../../../support/tax/documents/documents.go) · [totals.go](../../../../../support/documents/totals.go)

## Formula and rounding

GOBL calculates the supply tax at currency precision. For a positive amount, round up if the third digit after the decimal point is 5 or greater. Otherwise drop digits beyond cents. The final currency check rejects excess precision in reported totals.

## Expected calculation and worked example

EUR 0.49 × 19% = 0.0931, shown as 0.09. EUR 0.50 × 19% = 0.095, shown as 0.10. EUR 0.50 × 7% = 0.035, shown as 0.04.

## Edge cases

This check does not choose between per-line and grouped rounding for multiple supplies. Whole-unit settlement rounding is a separate option.

## Tests

[german_vat_test.go](../../../../../support/documents/german_vat_test.go) covers the below-half and exact-half boundaries and the resulting gross figures.
