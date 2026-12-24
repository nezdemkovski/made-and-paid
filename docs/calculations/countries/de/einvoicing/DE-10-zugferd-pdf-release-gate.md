# DE-10 · ZUGFeRD PDF release gate

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Return the hybrid PDF only after successful rendering and remediation.

## Legal basis

[Federal Ministry of Finance e-invoicing FAQ](https://www.bundesfinanzministerium.de/Content/DE/FAQ/e-rechnung.html) recognizes ZUGFeRD from 2.0.1 except MINIMUM and BASIC-WL. The service response check is an application control.

## Current implementation

[xinvoice.go](../../../../../support/tax/countries/de/xinvoice/xinvoice.go) · [invoice_exports.go](../../../../../actions/invoice_exports.go) · [gotenberg.go](../../../../../support/gotenberg/gotenberg.go)

## Formula and rounding

Send the invoice HTML and the EN 16931 CII payload as factur-x.xml to Gotenberg. Accept a successful conversion only when the residual header is exactly 0. No monetary rounding occurs in this gate.

## Expected calculation and worked example

A residual of 1 blocks delivery with EINVOICE_NOT_CONFORMANT. A missing header gives PDF_UNAVAILABLE.

## Edge cases

The HTTP tests substitute the renderer. The header alone cannot certify the legal content, check the visual copy against XML, or guarantee acceptance by a specific buyer.

## Tests

[einvoices_test.go](../../../../../tests/feature/einvoices_test.go) · [xinvoice_test.go](../../../../../support/tax/countries/de/xinvoice/xinvoice_test.go)
