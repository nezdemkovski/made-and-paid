# DE-09 · Electronic address and contact completion

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Fill missing export details without rewriting the issued snapshot.

## Legal basis

Product selection rules for the contact and electronic address fields in [XRechnung 3.0.2](https://xeinkauf.de/app/uploads/2024/07/XRechnung-v3.0.2.pdf#page=92). Contact completion cannot verify address ownership.

## Current implementation

[invoice_exports.go](../../../../../actions/invoice_exports.go) · [xinvoice.go](../../../../../support/tax/countries/de/xinvoice/xinvoice.go) · [de.go](../../../../../support/tax/countries/de/de.go)

## Formula and rounding

Fill missing contact name, phone and email separately from the current account and contact. Copy an address only if all three stored fields are blank and a complete replacement is available. For the buyer the country must also match. Each first email becomes the corresponding electronic endpoint.

## Expected calculation and worked example

A buyer with a stored street but no postcode keeps the incomplete address. A missing email can still be supplied from the current contact.

## Edge cases

A deleted contact leaves the snapshot in use. Required fields still missing after completion can prevent conversion. No amounts change.

## Tests

[einvoices_test.go](../../../../../tests/feature/einvoices_test.go) · [xinvoice_test.go](../../../../../support/tax/countries/de/xinvoice/xinvoice_test.go)
