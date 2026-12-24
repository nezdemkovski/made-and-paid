# DE-13 · Hybrid invoice attachment limits

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Read a structured invoice even when its compressed PDF is smaller than the XML.

## Legal basis

Product size limits. [Federal Ministry of Finance e-invoicing FAQ](https://www.bundesfinanzministerium.de/Content/DE/FAQ/e-rechnung.html) describes the role of structured data in a hybrid invoice.

## Current implementation

[inbox.go](../../../../../actions/inbox.go) · [read.go](../../../../../support/tax/countries/de/xinvoice/read.go)

## Formula and rounding

The inbox accepts a structured read up to 16 MiB. For a PDF, scan extracted attachments for the first case-insensitive match to factur-x.xml, zugferd-invoice.xml or xrechnung.xml. Read at most 16 MiB plus one byte of this stream and reject if that extra byte exists. Byte counts are exact.

## Expected calculation and worked example

An XML invoice with 128 KiB of whitespace can compress below its original length. Parsing the full attachment still yields EUR 2,142.00.

## Edge cases

A malformed PDF, missing attachment or unparseable payload yields no structured prefill. The XML limit is applied after PDF extraction and does not bound the PDF library’s internal memory use. Raw XML bypasses attachment selection.

## Tests

[compressed_test.go](../../../../../support/tax/countries/de/xinvoice/compressed_test.go) · [xinvoice_test.go](../../../../../support/tax/countries/de/xinvoice/xinvoice_test.go) · [einvoices_test.go](../../../../../tests/feature/einvoices_test.go)
