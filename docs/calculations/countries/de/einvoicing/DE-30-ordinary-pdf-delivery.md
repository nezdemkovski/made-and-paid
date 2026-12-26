# DE-30 · Ordinary PDF delivery

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026

## Purpose

Check whether a German supplier can send an ordinary PDF as the invoice under the German VAT e-invoicing rules. A readable copy accompanying a structured invoice serves a different purpose.

## Legal basis

[UStG § 14(1)–(2)](https://www.gesetze-im-internet.de/ustg_1980/__14.html) defines structured invoices, recipient consent and the domestic business mandate. [UStG § 27(38) nos. 1–2](https://www.gesetze-im-internet.de/ustg_1980/__27.html) sets the transmission deadlines and turnover limit. The [Federal Ministry of Finance guidance, paragraphs 62–64](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Umsatzsteuer/Umsatzsteuer-Anwendungserlass/2024-10-15-obligatorische-elektronische-rechnung.pdf?__blob=publicationFile) explains agreement on format, including implied consent. [UStDV § 33](https://www.gesetze-im-internet.de/ustdv_1980/__33.html), [§ 34](https://www.gesetze-im-internet.de/ustdv_1980/__34.html) and [§ 34a](https://www.gesetze-im-internet.de/ustdv_1980/__34a.html) cover qualifying small invoices, passenger tickets and small business invoices.

## Current implementation

[Ordinary PDF decision](../../../../../support/tax/countries/de/ordinary_pdf.go) · [Delivery checks](../../../../../actions/invoice_delivery_policy.go) · [Message lifecycle](../../../../../actions/emails.go) · [Recipient evidence](../../../../../database/migrations/2026_12_24_000026_contact_invoice_delivery.go) · [Message evidence](../../../../../database/migrations/2026_12_24_000027_pdf_delivery_evidence.go) · [Email fields](../../../../../resources/js/features/email/components/email-fields.tsx) · [Contact settings](../../../../../resources/js/features/subjects/components/subject-form.tsx) · [Archive](../../../../../actions/document_archive.go)

For German issuers the app applies the domestic timetable conservatively unless the sender confirms an exception or a transaction outside the mandate. It uses the invoice supply date, falling back to the date of issue as on the printed document. Verify the actual supply date before sending. Proformas, individual file downloads and links without an attachment are outside this PDF email check. A link alone gives no assurance that a structured invoice reached the customer.

Manual senders can declare consent for all recipients on this message. Saved contact consent applies only to its single matching address without a copy recipient. Automatic sends rely on the current contact record and the general transition. They cannot infer a 2027 turnover declaration or an exemption. Use structured delivery or a manual send with evidence when needed. The 2027 option records the sender’s threshold declaration without storing annual revenue. The app does not verify that declaration against a return.

Manual requests are checked before queueing. Every delivery attempt checks the current Berlin date and saved contact consent again. A refusal stops transmission and records the failure for queued mail. The prepared record distinguishes a one-off declaration from a match on the contact. Retain the underlying consent and tax evidence separately.

## Formula and rounding

Use Berlin calendar days for the actual supply and transmission. The caller confirms the scope. Domestic B2B requires a covered German supply to another entrepreneur for business purposes, with both parties established domestically under § 14(2). Check the establishment involved and any applicable exemption, including § 4 nos. 8–29. A billing address alone cannot establish scope.

| Confirmed scope | When the recipient has agreed to PDF |
| --- | --- |
| Domestic B2B, supply in 2025 or 2026 | Send by 31 December 2026. |
| Domestic B2B, supply in 2027 | Send by 31 December 2027 if the issuer’s 2026 total turnover under § 19(2) was at most €800,000. |
| Domestic B2B after the applicable deadline | Use a structured invoice. |
| Confirmed exception or outside the mandate | The domestic transition deadlines do not apply. |

Compare nonnegative euro amounts exactly in GOBL with up to two fractional digits. Reject unsupported precision. When the amount is absent, use the issuer’s explicit declaration of whether it met the limit. The check does not calculate annual turnover.

## Expected calculation and worked example

For a supply on 1 January 2027 sent on 31 December 2027 with consent, €800,000.00 qualifies and €800,000.01 requires a structured invoice. For a supply on 31 December 2026 sent on 1 January 2027, even zero turnover cannot extend the earlier deadline.

## Edge cases

Missing consent or refusal prevents ordinary PDF delivery. Unconfirmed scope, missing dates, supply before 2025 or after transmission, and missing or invalid turnover when required leave eligibility unresolved. Check public procurement, foreign rules, contractual requirements, advance payments and corrections separately. The special EDI transition in § 27(38) no. 3 does not cover ordinary PDF email.

## Tests

[Berlin boundaries, consent, exceptions and turnover precedence](../../../../../support/tax/countries/de/ordinary_pdf_test.go)

[Recipient matching, turnover declaration, year rollover and federal portal refusal](../../../../../tests/feature/german_delivery_test.go)
