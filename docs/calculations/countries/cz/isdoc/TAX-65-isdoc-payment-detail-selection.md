# TAX-65 · ISDOC payment detail selection

[Register](../../../README.md) · [Czechia / isdoc](../../../tax.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Choose one due date and destination account from imported payment instructions.

## Legal basis

**Scope** ISDOC 6.0.2

The [ISDOC 6.0.2 XSD PaymentType and DetailsType](https://isdoc.cz/6.0.2/doc-en/isdoc-invoice-6_0_2_xsd) permits optional details and alternative sets of fields. Taking the first detail block and building a domestic account string are importer choices. The first due date need not cover every payment.

## Current implementation

[parse.go](../../../../../support/tax/countries/cz/isdoc/parse.go#L156)

## Formula and rounding

Skip payments without details. Take the first details block, extract the due date and variable symbol, remove whitespace from the IBAN and retain valid IBAN and BIC values. Append the bank code after a slash only when an account ID exists. Stop even if some fields are missing.

## Expected calculation and worked example

For a first payment without details followed by ID `123456789`, bank code `0800` and a due date of 12 December, the selected account is `123456789/0800` and the due date is 12 December.

## Edge cases

A first details block containing only document references prevents a later bank instruction from supplying the account.

## Tests

See [parse_test.go](../../../../../support/tax/countries/cz/isdoc/parse_test.go#L51) and [parse_test.go](../../../../../support/tax/countries/cz/isdoc/parse_test.go#L98) for related scenarios. The worked example and edge case are independent checks.
