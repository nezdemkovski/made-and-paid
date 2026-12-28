# DOC-56 · Historical advance quantity split

[Register](../../README.md) · [Documents and payments](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `8e85d69`

## Purpose

Represent a partially prepaid single line as two internal lines so GOBL can price each at its own VAT rate.

## Legal basis

[DOC-26](DOC-26-vat-balance-after-advances.md) covers the Czech transitions of 2024 and 2027 under [VAT Act § 37a](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20270101#p37a). The quantity precision and fallback representation are implementation choices.

## Current implementation

[settlementLines](../../../../support/documents/rate_change.go#L34) prepares the inputs before [Calculate](../../../../support/documents/calculate.go#L57) calculates the document. [DOC-57](DOC-57-combined-settlement-line-summary.md) describes the single summary shown afterwards.

## Formula and rounding

Let H be the sum of historical bases, including the corresponding VAT only for tax-inclusive pricing. Let P and Q be the original unit price and quantity. For 0 < H < P × Q, divide H by P using [GOBL proportions](../../../../support/tax/decimal/proportion.go) rounded to three places, half away from zero. Call the result U. If U × P equals H exactly, keep P and assign quantities U and Q − U. Otherwise use one unit per portion, priced at H and P × Q − H.

## Expected calculation and worked example

With three units at 75 CZK net and a historical base of 100, the candidate quantity is 1.333. Multiplying back gives 99.975, so the two internal prices are 100 and 125 for one unit each. For two units at 100 and the same advance, one whole unit at each rate works exactly.

## Edge cases

The split requires a single positive 12% Czech line with a supply date from 2024, VAT charged and no reverse charge or self-assessment. Historical advances must share one former rate and precede any current-rate advances. The former rates are 10% or 15% received before 2024, and 21% received before 2027 for a supply from 2027. Rows without VAT groups are skipped. Full historical coverage keeps the original quantity and price at the historical rate. Ineligible inputs retain the original lines for subsequent calculation and issuance checks.

## Tests

[Exact and fractional quantities, gross pricing and refunds](../../../../support/documents/czech_vat_regression_test.go#L255) check totals and exported amounts. [Issuance](../../../../tests/feature/document_amounts_regression_test.go#L149) checks rejection of an ambiguous multi-line allocation and acceptance of a two-unit line. [Internal rate split](../../../../support/documents/rate_change_test.go) checks the intermediate quantities, exact price reconstruction and fallback when an amount exceeds the GOBL conversion range.
