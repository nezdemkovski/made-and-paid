# DE-28 · Document archive and history

[Register](../../../README.md) · [Germany](../../../de.md) · [Operating procedure](../../../../german-document-retention.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Reconstruct what the issuer recorded, rendered and submitted to the mail server. Preserve the structured part of received invoices even when the working file leaves the inbox.

## Legal basis

[AO § 146(4)](https://www.gesetze-im-internet.de/ao_1977/__146.html) addresses traceable changes. [UStG § 14b](https://www.gesetze-im-internet.de/ustg_1980/__14b.html) and the [BMF guidance on e-invoices](https://www.bundesfinanzministerium.de/Content/DE/FAQ/e-rechnung.html) cover retention of invoices and original structured data. These technical controls contribute to the operator's procedure. They do not certify its implementation.

## Current implementation

[Persistence and history](../../../../../database/migrations/2026_12_24_000025_document_archive.go) · [Artifact storage and export](../../../../../actions/document_archive.go) · [Inbox](../../../../../actions/inbox.go) · [File lifecycle](../../../../../actions/files.go) · [Structured exports](../../../../../actions/invoice_exports.go) · [PDF](../../../../../actions/invoice_pdfs.go) · [Delivery](../../../../../actions/invoice_email_formats.go) · [Owner download](../../../../../handlers/documentarchives/documentarchives.go) · [Route](../../../../../routes/web_settings.go) · [Exports page](../../../../../resources/js/pages/Exports/Index.tsx)

## Formula and rounding

An issued German invoice receives an append-only JSON snapshot. Subsequent changes, deletion and invoice events have separate records. Read the transaction identifier together with the invoice ID to correlate changes and actor events. Existing issued rows are baseline snapshots. A render is identified by account, invoice, file name and the digest of its source. Exact retries use the prepared primary document for the message. SMTP acceptance appends a separate record. The ZIP lists records in ID order with a SHA-256 digest for each original. The [offline checker](../../../../../scripts/check-document-archive.py) also compares every member against a separately protected inventory. No amount is recalculated.

For an ordinary invoice PDF the prepared record retains pdf_basis and pdf_consent. True records the sender’s declaration for that message. False means delivery relied on the matching contact’s consent. Keep the underlying agreement separately. See [PDF delivery](DE-30-ordinary-pdf-delivery.md).

## Expected calculation and worked example

Download one XRechnung twice, receive that XML as an incoming invoice and then empty the working copies. The archive retains one rendered XML, one received XML and a history of the issued document. Their content digests agree. The two records have different purposes and identifiers.

## Edge cases

Ordinary drafts have no issued snapshot. A recognised structured invoice is retained on inbox receipt. Other expense evidence is retained on attachment. A file that fails parsing needs operator review. Only the owner of the current German company can download the archive. The download link identifies the company shown on the exports page. A different active company or missing ID stops the request before streaming. A scheduled email with a failed first attempt has no acceptance record until the transport accepts it.

## Tests

[History and separation](../../../../../tests/feature/german_archive_test.go) · [Attachment bytes, retries and permissions](../../../../../tests/feature/email_formats_test.go)
