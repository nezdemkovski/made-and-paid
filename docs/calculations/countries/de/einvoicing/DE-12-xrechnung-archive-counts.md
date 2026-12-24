# DE-12 · XRechnung archive counts

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Count invoices included in and omitted from a structured archive.

## Legal basis

Product export policy. [UStG § 14b](https://www.gesetze-im-internet.de/ustg_1980/__14b.html) separately governs invoice retention. An export that omits documents cannot stand in for a complete retained set.

## Current implementation

[Create.tsx](../../../../../resources/js/pages/Exports/Create.tsx) · [Index.tsx](../../../../../resources/js/pages/Exports/Index.tsx)

[exports.go](../../../../../actions/exports.go) · [invoice_exports.go](../../../../../actions/invoice_exports.go) · [xinvoice.go](../../../../../support/tax/countries/de/xinvoice/xinvoice.go)

## Formula and rounding

For the selected rows, keep convertible invoices. Included count equals the length of that list. Omitted count equals selected count minus included count. Lock versions only for retained rows when requested. Counts are integers.

## Expected calculation and worked example

Of three selected invoices, two successful conversions produce two XML entries and one omission.

## Edge cases

If no invoice converts, refuse the archive with EINVOICE_NONE_CONVERTIBLE. Unexpected conversion errors stop the export. The German ZIP descriptor is for XRechnung.

## Tests

[einvoices_test.go](../../../../../tests/feature/einvoices_test.go)
