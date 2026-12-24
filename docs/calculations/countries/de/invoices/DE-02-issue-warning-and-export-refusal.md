# DE-02 · Issue warning and export refusal

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Decide when to warn, when to refuse a conversion and which supplier details to use.

## Legal basis

[UStG § 14(4)](https://www.gesetze-im-internet.de/ustg_1980/__14.html) and [UStDV § 34a](https://www.gesetze-im-internet.de/ustdv_1980/__34a.html) specify invoice contents. The warning, export restriction and snapshot policy are application decisions. A successful issue alone does not establish a compliant invoice.

## Current implementation

[documents_write.go](../../../../../mcpserver/documents_write.go) · [invoices.go](../../../../../handlers/invoices/invoices.go) · [download-export.ts](../../../../../resources/js/features/invoices/lib/download-export.ts) · [labels.ts](../../../../../resources/js/lib/labels.ts)

[accounts.go](../../../../../actions/accounts.go) · [invoice_exports.go](../../../../../actions/invoice_exports.go) · [mcp_document_write.go](../../../../../actions/mcp_document_write.go) · [mcp_document_write_templates.go](../../../../../actions/mcp_document_write_templates.go) · [faults.go](../../../../../support/documents/faults.go) · [de.go](../../../../../support/tax/countries/de/de.go) · [tax-number-due.tsx](../../../../../resources/js/features/settings/components/tax-number-due.tsx)

## Formula and rounding

Use [DE-01](DE-01-german-seller-tax-identifiers.md) against the current supplier before issue and the stored supplier on issued documents. A missing identifier triggers a warning. The missing-number fault blocks structured conversion but permits ordinary issue. A malformed number blocks issue. No amount comparison or rounding applies.

## Expected calculation and worked example

An invoice issued without either supported number stays blocked for XRechnung and ZUGFeRD after the seller adds a valid number. A new invoice can use the updated profile.

## Edge cases

A proforma preview alone does not issue the follow-up invoice. Active recurring invoices are checked on save and resume. Adding current contact details for conversion cannot replace a missing tax identifier on the stored document.

## Tests

[einvoices_test.go](../../../../../tests/feature/einvoices_test.go) · [mcp_documents_write_test.go](../../../../../tests/feature/mcp_documents_write_test.go) · [company-country.spec.ts](../../../../../tests/e2e/tests/company-country.spec.ts) · [germany_test.go](../../../../../support/documents/germany_test.go)
