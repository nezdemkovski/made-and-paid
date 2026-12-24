# DE-19 · Recurring invoice validation

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Check whether a German recurring invoice can be issued when its schedule is activated.

## Legal basis

[UStG § 14](https://www.gesetze-im-internet.de/ustg_1980/__14.html) and [UStDV § 34a](https://www.gesetze-im-internet.de/ustdv_1980/__34a.html) govern invoice particulars. The timing of this application warning is a product choice.

## Current implementation

[generators.go](../../../../../actions/generators.go) · [resumed_generators.go](../../../../../actions/resumed_generators.go) · [invoices.go](../../../../../actions/invoices.go) · [invoice_build.go](../../../../../actions/invoice_build.go) · [mcp_document_write_templates.go](../../../../../actions/mcp_document_write_templates.go) · [Index.tsx](../../../../../resources/js/pages/Generators/Index.tsx) · [Show.tsx](../../../../../resources/js/pages/Generators/Show.tsx) · [faults.go](../../../../../support/tax/country/faults.go) · [registry.go](../../../../../support/tax/country/registry.go) · [countries.go](../../../../../support/tax/countries/countries.go) · [faults.go](../../../../../support/documents/faults.go)

## Formula and rounding

Validate an active template with the issue checks, including on resume. The registry maps GOBL faults to fields and distinguishes export-only faults. The missing tax identifier can trigger a warning while other validation errors still block activation. This does not change recurrence dates or amounts.

## Expected calculation and worked example

A paused template with invalid buyer details can be edited. Resuming it runs issue validation again and fails until corrected.

## Edge cases

Template approval does not certify future invoice contents. Proformas and inactive schedules do not trigger the MCP missing-number flag.

## Tests

[einvoices_test.go](../../../../../tests/feature/einvoices_test.go) · [mcp_documents_write_test.go](../../../../../tests/feature/mcp_documents_write_test.go) · [faults_test.go](../../../../../support/documents/faults_test.go)
