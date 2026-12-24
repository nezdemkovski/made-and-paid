# DE-11 · Public invoice format availability

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Show formats the issued invoice can be converted to.

## Legal basis

Product choice. [UStG § 14](https://www.gesetze-im-internet.de/ustg_1980/__14.html) provides the structured invoice context. A menu entry does not determine the duty to issue an electronic invoice.

## Current implementation

[Show.tsx](../../../../../resources/js/pages/PublicInvoices/Show.tsx)

[de.go](../../../../../support/tax/countries/de/de.go) · [invoice_exports.go](../../../../../actions/invoice_exports.go) · [formats.go](../../../../../support/documents/formats.go)

## Formula and rounding

Start with formats for the supplier country. Attempt document conversion for each. Skip a document validation refusal and propagate other errors. No invoice totals are added or rounded.

## Expected calculation and worked example

An otherwise complete German invoice with no buyer reference can still offer ZUGFeRD while omitting XRechnung.

## Edge cases

This check runs before PDF rendering. A later renderer outage can prevent download. The interface language does not choose the available formats.

## Tests

[einvoices_test.go](../../../../../tests/feature/einvoices_test.go)
