# DE-27 · Invoice email attachments

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Send the invoice in the recipient's selected format, keep an explicit one-off override local to that send and preserve the rendered invoice across delivery retries.

## Legal basis

[UStG § 14](https://www.gesetze-im-internet.de/ustg_1980/__14.html) and the [BMF e-invoicing FAQ](https://www.bundesfinanzministerium.de/Content/DE/FAQ/e-rechnung.html) distinguish structured invoices from other invoices. This selection is a delivery setting. The issuer determines the required format, recipient consent, applicable transition period and any public-sector transmission channel.

## Current implementation

[Contact defaults](../../../../../actions/contact_forms.go) · [Partial contact updates](../../../../../actions/contact_changes.go) · [Contact editor](../../../../../resources/js/features/subjects/components/subject-form.tsx) · [Format picker](../../../../../resources/js/features/email/components/invoice-attachment-select.tsx) · [Email form](../../../../../resources/js/features/email/components/email-fields.tsx)

[Stored choice](../../../../../database/migrations/2026_12_24_000024_invoice_email_formats.go) · [Queue and delivery](../../../../../actions/emails.go) · [Automatic](../../../../../actions/email_automation.go) · [Bulk](../../../../../actions/bulk.go) · [API](../../../../../actions/document_messages.go) · [MCP preview](../../../../../actions/mcp_delivery.go) · [Attachment rendering](../../../../../actions/invoice_email_formats.go) · [Archive](../../../../../actions/document_archive.go)

## Formula and rounding

The company determines which structured formats are available. An invoice contact can request `pdf`, `xrechnung` or `zugferd` via `invoice_email_format`. Clearing the setting restores the ordinary PDF attachment rules. A format preference explicitly requests an attachment for invoice, final-invoice and tax-document emails. Reminders, thanks, estimates and proformas keep their existing defaults.

A manual `attachment_format` takes precedence for one email. The API can suppress an inherited preference with `attach_pdf: false` and no explicit format. An unavailable public link still requires an attachment when the template contains the link placeholder. MCP sends record the requested format in the approval preview. The queue stores the resolved format. Rendering uses the existing export path without changing amounts or rounding.

## Expected calculation and worked example

A recipient requests XRechnung. A sender selects PDF once. The recipient gets a PDF for that email and the next invoice draft still offers XRechnung. A recurring invoice for a ZUGFeRD recipient prepares a hybrid PDF. If SMTP refuses the first attempt, a retry reuses that message's archived primary document.

## Edge cases

Reject unavailable formats and missing buyer references before queueing. Resolve queued messages within their company. For manual emails carrying a sender membership, recheck that membership and its invoice write permission before sending. Recheck the invoice at delivery. A conversion failure cannot substitute a plain PDF. A prepared file alone is not evidence that the mail server accepted it. The sent entry records mail server acceptance, not delivery to the recipient's inbox. Other user-uploaded attachments follow the existing storage lookup.

## Tests

[Scheduled XML, hybrid PDF, invalid exports and SMTP retry](../../../../../tests/feature/email_formats_test.go) · [Recipient setting and manual override](../../../../../tests/e2e/tests/invoice-email-formats.spec.ts) · [Existing PDF and estimate defaults](../../../../../tests/feature/contact_email_test.go)
