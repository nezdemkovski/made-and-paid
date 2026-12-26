# DE-14 · Received currency and control totals

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Display comparison amounts without inventing a conversion rate.

## Legal basis

Product mapping of parsed amounts. [UStG § 14](https://www.gesetze-im-internet.de/ustg_1980/__14.html) describes invoice content. The import does not establish a tax conversion rate.

## Current implementation

[read.go](../../../../../support/tax/countries/de/xinvoice/read.go) · [received.go](../../../../../support/tax/country/received.go) · [expense_prefills.go](../../../../../actions/expense_prefills.go)

## Formula and rounding

Set exchange rate to one for EUR and zero as a missing-rate marker otherwise. When GOBL returns totals, copy total including VAT and VAT separately. For a [credit note](DE-26-german-correction-direction.md) negate both comparison amounts once, so a credit reduces expenses. Mark VAT applicable exactly when the parsed tax amount is nonzero. No additional rounding occurs.

## Expected calculation and worked example

EUR 1,800 net plus EUR 342 tax gives a comparison total of EUR 2,142 and an exchange rate of one.

## Edge cases

A zero VAT amount alone cannot identify the legal reason for no tax. Missing totals stay absent. Confirm the conversion for foreign currency before saving.

## Tests

[German completeness scenarios](../../../../../support/documents/german_completeness_test.go) · [xinvoice_test.go](../../../../../support/tax/countries/de/xinvoice/xinvoice_test.go) · [einvoices_test.go](../../../../../tests/feature/einvoices_test.go)
