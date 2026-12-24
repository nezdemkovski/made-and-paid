# DE-06 · German standard VAT in structured invoices

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026

## Purpose

Preserve standard-rate amounts when a German issuer exports a domestic service.

## Legal basis

[UStG § 12(1)](https://www.gesetze-im-internet.de/ustg_1980/__12.html) sets the 19% standard rate. The check covers an ordinary taxable consultancy service in December 2026 with no concessions, advances or reverse charge. [Federal Ministry of Finance e-invoicing FAQ](https://www.bundesfinanzministerium.de/Content/DE/FAQ/e-rechnung.html) describes eligible formats.

## Current implementation

[de.go](../../../../../support/tax/countries/de/de.go) · [formats.go](../../../../../support/documents/formats.go) · [xinvoice.go](../../../../../support/tax/countries/de/xinvoice/xinvoice.go)

## Formula and rounding

GOBL calculates the net line from quantity and net price, applies the German standard rate and includes VAT in the total. XRechnung carries UBL amounts. The ZUGFeRD payload carries CII amounts. Both serialize the payable sum to EUR cents without another tax calculation.

## Expected calculation and worked example

10 hours at EUR 180 give EUR 1,800 net. VAT is EUR 342 and the payable sum is EUR 2,142.00.

## Edge cases

The issuer selects the module. This case does not establish a rate for reduced or zero-rated supplies or certify every field of a converted invoice.

## Tests

[xinvoice_test.go](../../../../../support/tax/countries/de/xinvoice/xinvoice_test.go) · [einvoices_test.go](../../../../../tests/feature/einvoices_test.go)
