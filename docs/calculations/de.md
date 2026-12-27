# Germany

[Calculation register](README.md) · [Shared document calculations](documents.md) · [Review history](reviews.md#germany-on-24-december-2026)

See [archive and recovery procedures](../german-document-retention.md) for responsibilities and limitations.

## Scope on 24 December 2026

The issuer's permanent country selects the German module. Of 48 rules, 13 are verified for their stated scope, eight are partial and 27 describe product choices. Check the source evidence before applying a classification.

## Accounting and banking

Open **Reports → German accounting** or use Exports. Members need access to reports, invoices and expenses to download source data. The download must identify the company displayed on the page. A changed company requires a refresh before retrying. Members with report write access can set the start year. Accountants and readers can inspect the saved value.

| Task | Supported scope | Review before use |
|---|---|---|
| Small business monitoring | 2025 to 2027, actual receipts and the start year in report settings | Check prior-year history, off-platform cash, excluded supplies and any waiver. A warning does not change VAT status. |
| UStVA and ZM | Monthly or quarterly 2026 and 2027 working figures, payment-month FX, service advances and JSON download. Small businesses see a purchase-only worksheet without input deduction. | Review flagged sales, input deductions and EU transaction classifications. Confirm the filing period for each return separately. Submission and acceptance take place outside the app. |
| DATEV | Monthly 2025 to 2027 EXTF files, SKR03 or SKR04, invoice copies and available expense attachments | Check the revenue account for flagged § 19 exclusions, reconcile the manifest, check personal accounts and tax keys and perform a trial import with the adviser. Direct DATEV connectivity and a verified import remain open. |
| Anlage EÜR | Selected 2025 to 2027 fields, 2027 without line numbers until the BMF publishes the form, recorded payments, category tags and a payment ledger | Check whether flagged receipts in field 111 also belong in field 119. Verify § 11 timing and complete all unrepresented categories before filing. |
| Banking | German IBAN lookup, statement files, reference matching and ECB reference quotes on payments | Review grouped or ambiguous transactions, missing rates and overlapping imports. Bank feeds require a separate provider. |

The operating business determines the legal treatment. Reports are drafts. No filing receipt, statutory audit or certification is implied.

## Choosing an invoice format

The [Federal Ministry of Finance guidance](https://www.bundesfinanzministerium.de/Content/DE/FAQ/e-rechnung.html) and [UStG § 27(38)](https://www.gesetze-im-internet.de/ustg_1980/__27.html) distinguish receipt from issuance. Domestic businesses need to be able to receive structured invoices from 2025. For in-scope domestic B2B sales in 2026, transitional rules still permit paper or, with consent, other electronic invoices. The turnover-based transition through 2027 uses prior-year turnover up to EUR 800,000. Public procurement can impose separate requirements. Format availability in the app does not decide the legal obligation or the recipient's acceptance.

Check the supplier's [identifier](countries/de/invoices/DE-01-german-seller-tax-identifiers.md) before issuance. The app supports a Steuernummer or VAT ID. A separate Kleinunternehmer-ID and automated [§ 19 eligibility](countries/de/invoices/DE-03-small-business-status-selection.md) are outside this module. Selecting small-business mode records the seller's classification.

[German corrections](countries/de/einvoicing/DE-26-german-correction-direction.md) keep the original invoice number and date. The worked example covers a VAT change with a zero balance.

## Cases requiring transaction evidence

- [Intra-Community goods](countries/de/vat/DE-22-intra-community-goods-treatment.md) require evidence of movement and the recipient's status.
- [Exports](countries/de/vat/DE-23-export-goods-treatment.md) require evidence of departure. A foreign address alone cannot establish exemption.
- [Reverse charge](countries/de/vat/DE-24-reverse-charge-precedence.md) depends on the type and place of supply and who owes the tax.
- [Foreign currency VAT](countries/de/vat/DE-25-foreign-currency-vat.md) requires a permitted rate for the relevant period.

## All German rules

| ID | Calculation | Status |
|---|---|---|
| [DE-01](countries/de/invoices/DE-01-german-seller-tax-identifiers.md) | German seller tax identifiers | Verified |
| [DE-02](countries/de/invoices/DE-02-issue-warning-and-export-refusal.md) | Issue warning and export refusal | Product |
| [DE-03](countries/de/invoices/DE-03-small-business-status-selection.md) | Small business status selection | Product |
| [DE-04](countries/de/invoices/DE-04-small-business-invoice-exemption.md) | Small business invoice exemption | Verified |
| [DE-05](countries/de/invoices/DE-05-low-value-invoice-warnings.md) | Low value invoice warnings | Product |
| [DE-06](countries/de/einvoicing/DE-06-german-standard-vat-in-structured-invoices.md) | German standard VAT in structured invoices | Verified |
| [DE-07](countries/de/einvoicing/DE-07-xrechnung-buyer-reference.md) | XRechnung buyer reference | Verified |
| [DE-08](countries/de/einvoicing/DE-08-electronic-delivery-date-and-receiver.md) | Electronic delivery date and receiver | Product |
| [DE-09](countries/de/einvoicing/DE-09-electronic-address-and-contact-completion.md) | Electronic address and contact completion | Product |
| [DE-10](countries/de/einvoicing/DE-10-zugferd-pdf-release-gate.md) | ZUGFeRD PDF release gate | Product |
| [DE-11](countries/de/einvoicing/DE-11-public-invoice-format-availability.md) | Public invoice format availability | Product |
| [DE-12](countries/de/einvoicing/DE-12-xrechnung-archive-counts.md) | XRechnung archive counts | Product |
| [DE-13](countries/de/einvoicing/DE-13-hybrid-invoice-attachment-limits.md) | Hybrid invoice attachment limits | Product |
| [DE-14](countries/de/einvoicing/DE-14-received-currency-and-control-totals.md) | Received currency and control totals | Product |
| [DE-15](countries/de/einvoicing/DE-15-received-line-quantities-and-rates.md) | Received line quantities and rates | Product |
| [DE-16](countries/de/einvoicing/DE-16-received-references-dates-and-payment-instructions.md) | Received references dates and payment instructions | Product |
| [DE-17](countries/de/einvoicing/DE-17-received-supplier-identity.md) | Received supplier identity | Product |
| [DE-18](countries/de/invoices/DE-18-payment-and-issuance-warnings.md) | Payment and issuance warnings | Product |
| [DE-19](countries/de/invoices/DE-19-recurring-invoice-validation.md) | Recurring invoice validation | Product |
| [DE-20](countries/de/vat/DE-20-domestic-vat-rates.md) | Domestic VAT rates | Verified |
| [DE-21](countries/de/vat/DE-21-vat-cent-rounding.md) | VAT cent rounding | Verified |
| [DE-22](countries/de/vat/DE-22-intra-community-goods-treatment.md) | Intra-community goods treatment | Verified |
| [DE-23](countries/de/vat/DE-23-export-goods-treatment.md) | Export goods treatment | Verified |
| [DE-24](countries/de/vat/DE-24-reverse-charge-precedence.md) | Reverse charge precedence | Verified |
| [DE-25](countries/de/vat/DE-25-foreign-currency-vat.md) | Foreign currency VAT | Verified |
| [DE-26](countries/de/einvoicing/DE-26-german-correction-direction.md) | German correction direction | Product |
| [DE-27](countries/de/einvoicing/DE-27-invoice-email-attachments.md) | Invoice email attachments | Product |
| [DE-28](countries/de/einvoicing/DE-28-document-archive.md) | Document archive and history | Product |
| [DE-29](countries/de/einvoicing/DE-29-invoice-retention-window.md) | Invoice retention window | Product |
| [DE-30](countries/de/einvoicing/DE-30-ordinary-pdf-delivery.md) | Ordinary PDF delivery | Verified |
| [DE-31](countries/de/einvoicing/DE-31-federal-invoice-routing.md) | Federal invoice routing | Verified |
| [DE-32](countries/de/einvoicing/DE-32-ozg-re-email.md) | OZG-RE email submission | Product |
| [DE-37](countries/de/vat/DE-37-small-business-turnover-thresholds.md) | Small business thresholds, same-day refunds and crossing invoice | Verified |
| [DE-38](countries/de/vat/DE-38-qualifying-receipts.md) | Qualifying receipts and saved exclusions | Partial |
| [DE-39](countries/de/vat/DE-39-vat-recognition-dates.md) | VAT recognition dates, linked advances and refunds, including monthly receipt rounding, foreign balances and zero-gross corrections | Partial |
| [DE-33](countries/de/vat/DE-33-advance-vat-return.md) | Advance VAT return and prepaid supplies | Partial |
| [DE-34](countries/de/vat/DE-34-input-vat-and-eu-purchases.md) | Input VAT, saved deductions, EU self-assessment and foreign service advances | Partial |
| [DE-35](countries/de/vat/DE-35-recapitulative-statement.md) | Recapitulative statement and prepaid services | Partial |
| [DE-36](countries/de/vat/DE-36-monthly-quote-publications.md) | Monthly quote publications and scheduled import | Product |
| [DE-40](countries/de/banking/DE-40-payment-reference.md) | Electronic reference validation and legacy CSV overlap | Product |
| [DE-41](countries/de/banking/DE-41-bank-directory.md) | German IBAN bank lookup and directory updates | Product |
| [DE-42](countries/de/banking/DE-42-camt-053.md) | CAMT.053 bookings, batches and reversals | Product |
| [DE-43](countries/de/banking/DE-43-mt940.md) | MT940 balances, bank IDs and reversals | Product |
| [DE-44](countries/de/banking/DE-44-ecb-payment-rate.md) | ECB payment reference rate | Product |
| [DE-50](countries/de/accounting/DE-50-datev-postings.md) | DATEV monthly postings, § 19 accounts and exclusion review, per-band tax keys and precision | Partial |
| [DE-51](countries/de/accounting/DE-51-eur-cash-timing.md) | EÜR cash timing and overpayment review | Partial |
| [DE-52](countries/de/accounting/DE-52-eur-fields.md) | EÜR receipt fields by VAT rate, § 19 exclusion review and input VAT | Partial |
| [DE-53](countries/de/accounting/DE-53-domestic-input-review.md) | Domestic input VAT review by purchase band | Product |
