# DE-32 · OZG-RE email submission

[Register](../../../README.md) · [Germany](../../../de.md) · [Federal routing](DE-31-federal-invoice-routing.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 27 December 2026

## Purpose

Send one XRechnung to the German federal portal from an issued invoice after the user chooses the portal action. The service handles the outgoing email. The seller checks the portal response.

## Legal basis

[ERechV § 4](https://www.gesetze-im-internet.de/erechv/__4.html) covers registration and transmission. [§ 5](https://www.gesetze-im-internet.de/erechv/__5.html) sets the required invoice fields. Follow the [federal email instructions](https://e-rechnung-bund.de/ubertragungskanale/e-mail/) for the sender-specific destination, attachment restrictions and notification options. The [federal FAQ](https://e-rechnung-bund.de/faq/) explains routing, size limits and processing states. These rules describe the supported federal workflow. Individual Länder and other receiving systems have their own requirements.

## Current implementation

[Settings](../../../../../actions/email_settings.go) · [Portal checks](../../../../../actions/ozg_re.go) · [Delivery](../../../../../actions/emails.go) · [Archive](../../../../../actions/document_archive.go) · [Submission index](../../../../../database/migrations/2026_12_24_000028_ozg_re_messages.go) · [Company address](../../../../../database/migrations/2026_12_24_000029_ozg_re_address.go) · [Submission endpoint](../../../../../handlers/invoiceemails/invoiceemails.go)

1. Register the seller in OZG-RE. Copy the account-specific submission mailbox from the external invoice email option. Check that the buyer uses OZG-RE and confirm its Leitweg-ID.
2. Apply migrations 000028 and 000029 with scheduled work paused. Deploy matching web and worker builds. Set `OZG_RE_EMAIL_DOMAIN` on both to the exact domain after the @ in the verified submission address. Leave it empty to disable setup and sending. This domain is reserved for portal delivery across the installation. Keep test and production environments separate. Use a monitored sender and company or system SMTP. Other mail transports are disabled for portal submission because a lost acknowledgement can lead to duplicate delivery.
3. The German company owner saves the complete address under Sending preferences. Protect the mailbox and archived recipient data. Domain validation cannot establish ownership. Mark the contact as a federal contract and enter the Leitweg-ID in the invoice order field.
4. The submission endpoint requires the confirmation returned with the invoice email draft. The [confirmation dialog](../../../../../resources/js/features/email/components/document-email-dialog.tsx) shows the invoice, customer, amount and Leitweg-ID from that draft. Pending submissions link to Scheduled emails. The usual sending window applies. Each invoice requires an explicit submission. The confirmation covers a fingerprint of the destination, filename and XML. The server regenerates the file under an invoice lock, verifies the fingerprint and archives the exact XML in the same transaction as the message. Review the portal processing log and retain the response with the invoice. Enable portal notifications for failures or all changes.

## Formula and rounding

Require [DE-31](DE-31-federal-invoice-routing.md) and a first routing component of 991 or 992. Send exactly one XML file of at most 10,000,000 bytes. This conservative application limit interprets 10 MB in decimal units. No amount is recalculated by the mailer. The recipient comes from company settings. The customer address, CC, ordinary attachments and email template are excluded. If supporting documents are required, use a workflow that embeds them as instructed by the authority.

## Expected calculation and worked example

A scheduled invoice with a 992 route keeps its archived XML. A changed destination or different regenerated XML stops delivery. A 993 route requires the buyer's separate system.

## Edge cases

Only one scheduled or sent portal message can exist per company and invoice. An invoice already marked as sent is blocked separately. Check the portal history before uploading it manually. A manual mark does not establish a submission. While a submission is pending, the email draft reports the pending submission and manual marking is blocked. Cancel an unsent scheduled submission there before marking the invoice as sent.

If SMTP disconnects after the data transfer without an acknowledgement, the scheduled email and MCP responses flag the submission as unconfirmed. The pending receipt blocks cancellation, duplicate submission and automatic retries. Check the portal and ask the operator to compare the mail logs with the archived XML and submission time. Keep the receipt while the outcome is uncertain. When an operator records verified transport acceptance on the receipt, the next sweep records the sent event without sending another email. SMTP rejection details stay in the server record because they may include the private mailbox.

A sent event records mail transport acceptance. The app cannot determine portal validation, pickup, rejection or payment from that event. If the portal rejects a submission, check its report and agree the correction or resubmission process with the buyer. Keep the original and the response. No automated portal status import or resubmission is provided.

## Tests

[Company configuration](../../../../../tests/feature/email_settings_test.go) · [Submission and queue](../../../../../tests/feature/ozg_re_delivery_test.go) · [Browser and local SMTP](../../../../../tests/e2e/tests/ozg-re.spec.ts)
