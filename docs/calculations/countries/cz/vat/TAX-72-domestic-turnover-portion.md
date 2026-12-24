# TAX-72 · Domestic turnover portion

[Register](../../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Validate an explicitly supplied domestic amount on a mixed invoice or correction.

## Legal basis

[Czech VAT Act §4a](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p4a) defines domestic turnover. The sign and amount checks constrain the input. The issuer must classify the underlying supplies.

## Current implementation

[ValidTurnoverPortion](../../../../../support/tax/reports/turnover_portion.go), [Invoice creation and updates](../../../../../actions/invoice_build.go)

## Formula and rounding

Require the included classification, a nonzero portion with the sign of the local net subtotal and |portion| ≤ |subtotal|. Compare the supplied decimals directly without another rounding step.

## Expected calculation and worked example

Against a −100 CZK correction, −40 and −100 pass. Positive 40 and −100.01 fail.

## Edge cases

A zero subtotal admits no explicit portion. Omitting the field on an included invoice update preserves the previous portion, which must still fit the new subtotal. Clearing the field removes the override.

## Tests

[Signed limits](../../../../../support/tax/reports/turnover_portion_test.go), [Classification changes](../../../../../tests/feature/api_invoices_test.go)
