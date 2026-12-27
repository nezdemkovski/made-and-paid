# Documents, exchange rates and payments

Reviewed at `c569ad6`. See the [map](README.md) for test results and [Czech currency and exchange review](cz-formats.md) for specific legal and standards checks. The remaining rules describe code behavior only.

R rounds to the result currency’s precision and R₀ rounds to a whole unit. SQL uses the stored total’s scale. The symbol r denotes a rate as a fraction of one. Third-party library internals were outside this review.

## Precision and inputs

| ID | Calculation | Status |
|---|---|---|
| [DOC-01](shared/documents/DOC-01-currency-precision-limits.md) | Currency precision limits | Product |
| [DOC-02](shared/documents/DOC-02-percentage-point-conversion.md) | Percentage point conversion | Product |
| [DOC-03](shared/documents/DOC-03-intermediate-decimal-arithmetic.md) | Intermediate decimal arithmetic | Product |
| [DOC-04](shared/documents/DOC-04-money-and-quantity-serialization.md) | Money and quantity serialization | Product |
| [DOC-05](shared/documents/DOC-05-proportional-allocation.md) | Proportional allocation | Product |
| [DOC-06](shared/documents/DOC-06-default-local-currency.md) | Default local currency | Product |
| [DOC-07](shared/documents/DOC-07-effective-vat-rates.md) | Effective VAT rates | Verified |
| [DOC-08](shared/documents/DOC-08-exchange-rate-lookup.md) | Exchange rate lookup by issuer | Verified |
| [DOC-09](shared/documents/DOC-09-document-exchange-rate.md) | Document exchange rates, date changes and proforma payments | Verified |

## Lines, VAT and totals

| ID | Calculation | Status |
|---|---|---|
| [DOC-10](shared/documents/DOC-10-billable-and-free-lines.md) | Billable and free lines | Product |
| [DOC-11](shared/documents/DOC-11-vat-mode-selection.md) | VAT mode selection | Verified |
| [DOC-12](shared/documents/DOC-12-cross-border-zero-rate-classification.md) | Cross-border zero-rate classification | Verified |
| [DOC-13](shared/documents/DOC-13-tax-exclusive-line-totals.md) | Tax-exclusive line totals | Verified |
| [DOC-14](shared/documents/DOC-14-tax-inclusive-line-bases.md) | Tax-inclusive line bases | Verified |
| [DOC-15](shared/documents/DOC-15-vat-groups-and-invoice-totals.md) | VAT groups and invoice totals | Verified |
| [DOC-16](shared/documents/DOC-16-whole-unit-rounding-after-advances.md) | Whole-unit rounding after advances | Verified |
| [DOC-17](shared/documents/DOC-17-self-assessed-expense-vat.md) | Self-assessed expense VAT | Verified |
| [DOC-18](shared/documents/DOC-18-discount-by-vat-rate.md) | Discount by VAT rate | Verified |
| [DOC-19](shared/documents/DOC-19-local-currency-totals.md) | Local currency totals | Verified |
| [DOC-20](shared/documents/DOC-20-due-and-expiry-dates.md) | Due and expiry dates | Product |
| [DOC-21](shared/documents/DOC-21-correction-direction.md) | Correction direction | Verified |
| [DOC-22](shared/documents/DOC-22-cumulative-corrections.md) | Cumulative corrections | Product |

## Advances, payments and balances

| ID | Calculation | Status |
|---|---|---|
| [DOC-23](shared/payments/DOC-23-payment-split-across-vat-rates.md) | Payment split across VAT rates | Verified |
| [DOC-55](shared/payments/DOC-55-remaining-advance-by-vat-rate.md) | Remaining advance by VAT rate | Product |
| [DOC-24](shared/payments/DOC-24-tax-document-for-an-advance-payment.md) | Tax document for an advance payment | Verified |
| [DOC-25](shared/payments/DOC-25-unapplied-proforma-payments.md) | Unapplied proforma payments | Product |
| [DOC-26](shared/payments/DOC-26-vat-balance-after-advances.md) | VAT balance after advances | Verified |
| [DOC-27](shared/payments/DOC-27-local-settlement-by-vat-group.md) | Local settlement by VAT group | Verified |
| [DOC-28](shared/payments/DOC-28-payment-defaults-and-direction.md) | Payment defaults and direction | Product |
| [DOC-29](shared/payments/DOC-29-bank-movement-amount.md) | Bank movement amount | Product |
| [DOC-30](shared/payments/DOC-30-local-value-of-a-payment.md) | Local value of a payment | Verified |
| [DOC-31](shared/payments/DOC-31-payment-matching-tolerance.md) | Payment matching tolerance | Product |
| [DOC-32](shared/payments/DOC-32-booked-payment-total.md) | Booked payment total | Product |
| [DOC-33](shared/payments/DOC-33-outstanding-amounts-and-overpayments.md) | Outstanding amounts and overpayments | Product |
| [DOC-34](shared/payments/DOC-34-local-outstanding-balance.md) | Local outstanding balance | Product |
| [DOC-35](shared/payments/DOC-35-invoice-payment-percentage.md) | Invoice payment percentage | Product |
| [DOC-36](shared/payments/DOC-36-paid-status-determination.md) | Paid status determination | Product |
| [DOC-37](shared/payments/DOC-37-payment-completion-date.md) | Payment completion date | Verified |

## Previews, printing and exchange

| ID | Calculation | Status |
|---|---|---|
| [DOC-38](shared/documents/DOC-38-document-previews-and-import-comparison.md) | Document previews and import comparison | Product |
| [DOC-39](shared/documents/DOC-39-invoice-tab-counts-and-totals.md) | Invoice tab counts and totals | Product |
| [DOC-40](shared/documents/DOC-40-printed-balances.md) | Printed balances | Product |
| [DOC-41](shared/documents/DOC-41-printed-monetary-precision.md) | Printed monetary precision | Product |
| [DOC-42](shared/documents/DOC-42-payment-qr-amount.md) | Payment QR amount | Verified |
| [DOC-43](shared/documents/DOC-43-electronic-invoice-preparation.md) | Electronic invoice preparation and credit signs | Verified |

## Additional rules from the coverage review

| ID | Calculation | Status |
|---|---|---|
| [DOC-44](shared/payments/DOC-44-payment-removal-and-remaining-coverage.md) | Payment removal and remaining coverage | Product |
| [DOC-45](shared/payments/DOC-45-clearing-all-booked-payments.md) | Clearing all booked payments | Product |
| [DOC-46](shared/payments/DOC-46-payment-account-currency-eligibility.md) | Payment account currency eligibility | Product |
| [DOC-47](shared/payments/DOC-47-expense-payment-quote-inputs.md) | Expense payment quote inputs | Product |
| [DOC-48](shared/documents/DOC-48-document-currency-after-payment.md) | Document currency after payment | Product |
| [DOC-49](shared/payments/DOC-49-automatic-final-invoice-date.md) | Automatic final invoice date | Verified |
| [DOC-50](shared/payments/DOC-50-tax-document-eligibility-per-proforma-payment.md) | Tax document eligibility per proforma payment | Product |
| [DOC-51](shared/payments/DOC-51-advance-tax-document-edit-limit.md) | Advance tax document edit limit | Product |
| [DOC-52](shared/payments/DOC-52-rechecking-an-untaxed-advance.md) | Rechecking an untaxed advance | Product |
| [DOC-53](shared/payments/DOC-53-tax-document-settlement-count.md) | Tax document settlement count | Product |
| [DOC-54](shared/documents/DOC-54-vat-selection-in-expense-isdoc-exports.md) | VAT selection in expense ISDOC exports | Verified |

## Historical settlement lines

| ID | Calculation | Status |
|---|---|---|
| [DOC-56](shared/payments/DOC-56-historical-advance-quantity-split.md) | Historical advance quantity split | Product |
| [DOC-57](shared/payments/DOC-57-combined-settlement-line-summary.md) | Combined settlement line summary | Product |

## German invoice rules

See [Germany](de.md) for scope, transition dates and evidence requirements.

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
| [DE-37](countries/de/vat/DE-37-small-business-turnover-thresholds.md) | Small business turnover thresholds | Verified |
| [DE-38](countries/de/vat/DE-38-qualifying-receipts.md) | Qualifying receipts | Partial |
| [DE-39](countries/de/vat/DE-39-vat-recognition-dates.md) | VAT recognition dates, including zero-gross corrections | Partial |
| [DE-33](countries/de/vat/DE-33-advance-vat-return.md) | Advance VAT return | Partial |
| [DE-34](countries/de/vat/DE-34-input-vat-and-eu-purchases.md) | Input VAT, EU purchases and foreign service advances | Partial |
| [DE-35](countries/de/vat/DE-35-recapitulative-statement.md) | Recapitulative statement | Partial |
| [DE-36](countries/de/vat/DE-36-monthly-quote-publications.md) | Monthly quote publication checks | Product |
| [DE-40](countries/de/banking/DE-40-payment-reference.md) | Electronic reference validation and legacy CSV overlap | Product |
| [DE-41](countries/de/banking/DE-41-bank-directory.md) | German IBAN bank lookup | Product |
| [DE-42](countries/de/banking/DE-42-camt-053.md) | CAMT.053 booked entries and ambiguous references and reversal identity | Product |
| [DE-43](countries/de/banking/DE-43-mt940.md) | MT940 balances, bank IDs and reversals | Product |
| [DE-44](countries/de/banking/DE-44-ecb-payment-rate.md) | ECB payment reference rate | Product |
| [DE-50](countries/de/accounting/DE-50-datev-postings.md) | DATEV monthly postings | Partial |
| [DE-51](countries/de/accounting/DE-51-eur-cash-timing.md) | EÜR cash timing | Partial |
| [DE-52](countries/de/accounting/DE-52-eur-fields.md) | EÜR field assignment | Partial |
