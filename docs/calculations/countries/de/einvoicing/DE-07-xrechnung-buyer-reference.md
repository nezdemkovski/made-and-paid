# DE-07 · XRechnung buyer reference

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026

## Purpose

Route an invoice using the reference provided by the buyer.

## Legal basis

[XRechnung 3.0.2](https://xeinkauf.de/app/uploads/2024/07/XRechnung-v3.0.2.pdf#page=92) rule BR-DE-15 requires BT-10. [KoSIT releases](https://xeinkauf.de/xrechnung/versionen-und-bundles/) identify 3.0 as the applicable series in December 2026. [ERechV § 5](https://www.gesetze-im-internet.de/erechv/__5.html) requires a Leitweg-ID, bank details, payment terms and a seller email or De-Mail address for covered federal invoices. Include the supplier and order numbers when communicated at commissioning. Check the exceptions in paragraph 3 and the receiving authority’s instructions.

## Current implementation

[de.go](../../../../../support/tax/countries/de/de.go) · [xinvoice.go](../../../../../support/tax/countries/de/xinvoice/xinvoice.go) · [gobl.go](../../../../../support/documents/gobl.go) · [invoice_exports.go](../../../../../actions/invoice_exports.go)

## Formula and rounding

Use the order reference as the GOBL ordering code. Conversion to XRechnung requires a buyer reference. Map a missing reference to the order field. There is no amount or date calculation.

## Expected calculation and worked example

PO-77 appears as the buyer reference. Removing it from the same input blocks XRechnung while the tested ZUGFeRD conversion still succeeds.

## Edge cases

For ordinary buyers the check establishes presence. See [DE-31](DE-31-federal-invoice-routing.md) for the opt-in federal workflow. A generic purchase order number does not demonstrate a valid federal Leitweg-ID. Leading and trailing spaces are trimmed. Whitespace alone fails validation. Obtain the actual routing value. The single order field cannot carry a distinct supplier number, purchase order and routing value. Use a separate public-sector workflow where these are required. No federal portal submission or receipt is implied.

## Tests

[German completeness scenarios](../../../../../support/documents/german_completeness_test.go) · [xinvoice_test.go](../../../../../support/tax/countries/de/xinvoice/xinvoice_test.go) · [einvoices_test.go](../../../../../tests/feature/einvoices_test.go)
