# DE-27 · Invoice email attachments

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 26 December 2026

## Purpose

Send the invoice in the recipient's selected format, keep an explicit one-off override local to that send and preserve the rendered invoice across delivery retries.

## Legal basis

[UStG § 14](https://www.gesetze-im-internet.de/ustg_1980/__14.html) and the [BMF e-invoicing FAQ](https://www.bundesfinanzministerium.de/Content/DE/FAQ/e-rechnung.html) distinguish structured invoices from other invoices. This selection is a delivery setting. The issuer determines the required format, recipient consent, applicable transition period and any public-sector transmission channel.

For covered domestic B2B sales, check [UStG § 27(38)](https://www.gesetze-im-internet.de/ustg_1980/__27.html) against the supply and transmission dates. The general transition runs through 31 December 2026. In 2027 the ordinary PDF transition requires prior-year total turnover of at most EUR 800,000. A separate EDI provision has its own conditions. Obtain recipient consent where required. Check [small-value invoices](../invoices/DE-05-low-value-invoice-warnings.md), [small businesses](https://www.gesetze-im-internet.de/ustdv_1980/__34a.html) and [federal procurement](DE-07-xrechnung-buyer-reference.md) separately. A contact preference cannot establish consent or eligibility. See [ordinary PDF delivery](DE-30-ordinary-pdf-delivery.md) and [federal invoice routing](DE-31-federal-invoice-routing.md). The sender supplies the evidence. The application checks the declared basis at manual submission and again at delivery.

## Current implementation

[Contact defaults](../../../../../actions/contact_forms.go) · [Partial contact updates](../../../../../actions/contact_changes.go) · [Contact editor](../../../../../resources/js/features/subjects/components/subject-form.tsx) · [Format picker](../../../../../resources/js/features/email/components/invoice-attachment-select.tsx) · [Email form](../../../../../resources/js/features/email/components/email-fields.tsx)

[Stored choice](../../../../../database/migrations/2026_12_24_000024_invoice_email_formats.go) · [Approved content and legacy PDF migration](../../../../../database/migrations/2026_12_24_000031_approved_email_content.go) · [Queue and delivery](../../../../../actions/emails.go) · [Automatic](../../../../../actions/email_automation.go) · [Bulk](../../../../../actions/bulk.go) · [API](../../../../../actions/document_messages.go) · [MCP preview](../../../../../actions/mcp_delivery.go) · [Attachment rendering](../../../../../actions/invoice_email_formats.go) · [Archive](../../../../../actions/document_archive.go)

## Formula and rounding

The company determines which structured formats are available. An invoice contact can request `pdf`, `xrechnung` or `zugferd` via `invoice_email_format`. Clearing the setting restores the ordinary PDF attachment rules. A format preference requests an attachment for invoice, final-invoice and tax-document emails. Company attachment mode Off or an explicit contact opt-out suppresses that default. If a link placeholder cannot resolve to a public page, the required attachment retains the chosen format. Reminders, thanks, estimates and proformas keep their existing defaults.

A manual `attachment_format` takes precedence for one email. The API can suppress an inherited preference with `attach_pdf: false` and no explicit format. An unavailable public link still requires an attachment when the template contains the link placeholder. MCP sends record the requested format in the approval preview. The queue stores the resolved format. Rendering uses the existing export path without changing amounts or rounding. The migration records `pdf` for older messages that had `attach_pdf` enabled and no stored format.

MCP approval covers the sender name, sending and reply addresses, the resolved message and document, the selected attachment name and type, the XML or PDF rendering inputs, and the identity, metadata and contents of each extra file. A change before queueing requires a fresh approval. The queue retains a SHA-256 digest of the approved content. The worker checks the original grant, client permission and content before SMTP. A public view preserves approval. Revocation or changed content cancels the queued send. It renders from the checked XML and HTML and attaches the same file bytes it checked.

Manual delivery requires an active sender membership with invoice editing rights. Queued manual messages without an identifiable sender are cancelled. Automatic messages can run without a manual sender.

## Expected calculation and worked example

A recipient requests XRechnung. A sender selects PDF once. The recipient gets a PDF for that email and the next invoice draft still offers XRechnung. A recurring invoice for a ZUGFeRD recipient prepares a hybrid PDF. If SMTP refuses the first attempt, a retry reuses the archived primary document when the filename, media type, XML and HTML still match. A partial payment that changes the XML cancels the retry.

## Edge cases

Manual sends reject unavailable formats and missing buyer references before queueing. The [send dialog handler](../../../../../handlers/invoiceemails/invoiceemails.go) groups multiple missing fields under the attachment selector. Automatic sends validate at delivery and record a permanent document refusal as a failed message and invoice event without retrying SMTP. Resolve queued messages within their company. Recheck the invoice at delivery. A conversion failure cannot substitute a plain PDF. A prepared file alone is not evidence that the mail server accepted it. The sent entry records mail server acceptance, not delivery to the recipient's inbox. For automatic email with attachments, the first attempt fingerprints the invoice and its appearance before reading images. Once rendering inputs are available, retries compare those inputs. It records each extra file’s identity, name, media type and size. The first successful read fixes the digest of that file before SMTP. A retry sends only the bytes it checked. A changed file or a legacy retry without an inventory cancels the send.

## Tests

[MCP content checks and legacy senders](../../../../../tests/feature/mcp_email_test.go) · [Scheduled XML, hybrid PDF, invalid exports and SMTP retry](../../../../../tests/feature/email_formats_test.go) · [Recipient setting and manual override](../../../../../tests/e2e/tests/invoice-email-formats.spec.ts) · [Existing PDF and estimate defaults](../../../../../tests/feature/contact_email_test.go)
