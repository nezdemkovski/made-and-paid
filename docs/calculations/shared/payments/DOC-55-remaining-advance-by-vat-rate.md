# DOC-55 · Remaining advance by VAT rate

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Before issuing another tax document, check how much of each rate is still available for the payment.

## Legal basis

[Czech VAT Act §20a](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p20a) provides context for identifying a supply when payment arrives. The balance check is an application control. See [DOC-23](DOC-23-payment-split-across-vat-rates.md) for allocation.

## Current implementation

[RemainingAdvanceBands](../../../../support/documents/advance_bands.go), [Active tax documents](../../../../actions/invoice_payments.go)

## Formula and rounding

For each original rate, subtract the sum of base plus VAT on active prior documents at that rate from the original base plus VAT. Keep the exact gross remainder as the weight with zero VAT. The next step calculates the actual tax split.

## Expected calculation and worked example

A 12% band contains 2,000 + 240. Two prior documents each use 500 + 60. The remaining 1,120 can fund a payment of 1,120. A payment of 1,120.01 at 12% fails even if the 21% band has funds.

## Edge cases

Equivalent rates such as 12 and 12.00 share a balance. An unknown selected rate fails. Without a selection all weights stay in original order. The source rows remain intact.

## Tests

[Rate and balance boundaries](../../../../support/documents/advance_bands_test.go), [Earmarked payment](../../../../tests/feature/document_amounts_regression_test.go)
