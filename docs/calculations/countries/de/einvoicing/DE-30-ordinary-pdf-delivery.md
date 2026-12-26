# DE-30 · Ordinary PDF delivery

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Verified

**Last verified** 27 December 2026 for the stated scope

**Code reviewed** 27 December 2026

## Purpose

Check whether a German supplier can send an ordinary PDF as the invoice under the German VAT e-invoicing rules. A readable copy accompanying a structured invoice serves a different purpose.

## Legal basis

[UStG § 14(1)–(2)](https://www.gesetze-im-internet.de/ustg_1980/__14.html) defines structured invoices, recipient consent and the domestic business mandate. [UStG § 27(38) nos. 1–2](https://www.gesetze-im-internet.de/ustg_1980/__27.html) sets the transmission deadlines and turnover limit. The [Federal Ministry of Finance guidance, paragraphs 62–64](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Umsatzsteuer/Umsatzsteuer-Anwendungserlass/2024-10-15-obligatorische-elektronische-rechnung.pdf?__blob=publicationFile) explains agreement on format, including implied consent. [UStDV § 33](https://www.gesetze-im-internet.de/ustdv_1980/__33.html), [§ 34](https://www.gesetze-im-internet.de/ustdv_1980/__34.html) and [§ 34a](https://www.gesetze-im-internet.de/ustdv_1980/__34a.html) cover qualifying small invoices, passenger tickets and small business invoices.

## Current implementation

[Ordinary PDF decision](../../../../../support/tax/countries/de/ordinary_pdf.go)

`AssessOrdinaryPDF` evaluates one set of supplied facts. It returns a decision without reading contacts, queueing mail or recording consent. Email delivery does not yet call this function.

The caller supplies the scope, dates and recipient consent. An exact turnover amount takes precedence over a threshold declaration, even when they disagree. An invalid amount leaves turnover unresolved. The function does not verify declarations against a tax return.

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
