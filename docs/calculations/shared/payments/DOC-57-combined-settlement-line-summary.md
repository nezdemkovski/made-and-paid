# DOC-57 · Combined settlement line summary

[Register](../../README.md) · [Documents and payments](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `8e85d69`

## Purpose

Provide one summary for the original line after GOBL has priced two internal portions at different VAT rates.

## Legal basis

[DOC-26](DOC-26-vat-balance-after-advances.md) covers settlement under [VAT Act § 37a](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p37a). Reconstructing the displayed unit price is a product choice.

## Current implementation

[settlementSummary](../../../../support/documents/settlement_summary.go) combines the GOBL totals. [Calculate](../../../../support/documents/calculate.go#L89) replaces the summaries from [totalsOf](../../../../support/documents/totals.go) only when the [historical split](DOC-56-historical-advance-quantity-split.md) changed the number of lines.

## Formula and rounding

Use the GOBL subtotal as Base. Add VAT to that subtotal using the GOBL precision helpers to get WithVat. For net pricing, Amount is Base and NetUnitPrice keeps the original price. For tax-inclusive pricing, Amount is WithVat and NetUnitPrice is Base divided by the original quantity, rounded to four decimal places with ties away from zero. This step uses the full supply amounts before deducting advances.

## Expected calculation and worked example

A single unit priced at 227 CZK including tax covers an old portion of 100 + 15 and a current portion of 100 + 12. The summary shows Amount and WithVat of 227, Base of 200 and NetUnitPrice of 200.0000. After the advance of 115, the separate payable amount is 112.

## Edge cases

Use the quantity originally entered even if the split created two one-unit portions. When historical coverage changes only the rate, the original one-line summary path remains in use. The reconstructed gross excludes a separate whole-document rounding adjustment.

## Tests

[Settlement pricing scenarios](../../../../support/documents/czech_vat_regression_test.go#L195) assert the single line count, gross, tax, balance and exported due amount. [Combined summary](../../../../support/documents/settlement_summary_test.go) checks 100.01 divided by eight at the four-place tie and the net pricing branch.
