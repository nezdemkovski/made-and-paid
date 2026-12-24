# DE-17 · Received supplier identity

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Map supplier data for contact matching and prefill.

## Legal basis

Product mapping of invoice identity fields. [UStG § 14](https://www.gesetze-im-internet.de/ustg_1980/__14.html) distinguishes invoice identifiers. Import does not validate ownership.

## Current implementation

[read.go](../../../../../support/tax/countries/de/xinvoice/read.go) · [inbox.go](../../../../../actions/inbox.go) · [expense_prefills.go](../../../../../actions/expense_prefills.go)

## Formula and rounding

Require a nonblank supplier name. Join the tax country and VAT code when a code exists. From the first address join street and house number with a space, trim outer whitespace and copy locality, postcode and country. Empty text fields become absent.

## Expected calculation and worked example

Country DE and code 111111125 yield DE111111125. A first address in Berlin provides the city Berlin.

## Edge cases

A missing VAT code remains absent. When there is no matched contact, the form can suggest a supplier using the issuer country as a fallback for missing address country. This does not change the active company’s tax module.

## Tests

[xinvoice_test.go](../../../../../support/tax/countries/de/xinvoice/xinvoice_test.go) · [einvoices_test.go](../../../../../tests/feature/einvoices_test.go)
