# Czech tax, insurance, currency conversion and EET

Code reviewed at `c569ad6`. See [income tax and insurance findings](cz-income.md) and the [Czech review](cz.md) for the legal checks. Test links identify related scenarios. They do not establish coverage or execution. Amounts are CZK. ↑ means rounding up to a whole crown. An empty selection cannot determine filing obligations.

The [annual schedule](../../support/tax/countries/cz/incometax/constants.go#L64) covers 2025–27. Slash-separated annual values follow that order. A year listed in the code still needs verification against applicable legislation.

## Income and expenses

| ID | Calculation | Status |
|---|---|---|
| [TAX-01](countries/cz/income-tax/TAX-01-income-tax-estimate-period.md) | Income tax estimate period | Product |
| [TAX-02](countries/cz/income-tax/TAX-02-income-and-expense-recognition.md) | Income and expense recognition | Verified |
| [TAX-03](countries/cz/income-tax/TAX-03-percentage-expense-allowance.md) | Percentage expense allowance | Verified |
| [TAX-04](countries/cz/income-tax/TAX-04-saved-deduction-amounts.md) | Saved deduction amounts | Product |
| [TAX-05](countries/cz/income-tax/TAX-05-gift-deduction-threshold.md) | Gift deduction threshold | Verified |
| [TAX-06](countries/cz/income-tax/TAX-06-housing-loan-interest.md) | Housing loan interest | Verified |
| [TAX-07](countries/cz/income-tax/TAX-07-retirement-and-care-deductions.md) | Retirement and care deductions | Verified |
| [TAX-08](countries/cz/income-tax/TAX-08-taxable-base-rounding.md) | Taxable base rounding | Verified |
| [TAX-09](countries/cz/income-tax/TAX-09-progressive-personal-income-tax.md) | Progressive personal income tax | Verified |
| [TAX-10](countries/cz/income-tax/TAX-10-personal-and-spouse-credits.md) | Personal, spouse and EET credits | Verified |
| [TAX-11](countries/cz/income-tax/TAX-11-child-credits-and-bonus.md) | Child credits and bonus | Verified |

## Insurance, flat tax and balances

| ID | Calculation | Status |
|---|---|---|
| [TAX-12](countries/cz/income-tax/TAX-12-minimum-insurance-advances.md) | Minimum insurance advances | Verified |
| [TAX-13](countries/cz/income-tax/TAX-13-social-advance-schedule.md) | Social advance schedule | Verified |
| [TAX-14](countries/cz/income-tax/TAX-14-insurance-month-counts.md) | Insurance month counts | Verified |
| [TAX-15](countries/cz/income-tax/TAX-15-secondary-activity-participation.md) | Secondary activity participation | Verified |
| [TAX-16](countries/cz/income-tax/TAX-16-social-insurance-contribution.md) | Social insurance contribution | Verified |
| [TAX-17](countries/cz/income-tax/TAX-17-health-insurance-contribution.md) | Health insurance contribution | Verified |
| [TAX-18](countries/cz/income-tax/TAX-18-flat-tax-installments.md) | Flat-tax installments | Verified |
| [TAX-19](countries/cz/income-tax/TAX-19-eet-off-surcharge.md) | EET OFF surcharge | Verified |
| [TAX-20](countries/cz/income-tax/TAX-20-income-tax-advance-entry.md) | Income tax advance entry | Verified |
| [TAX-21](countries/cz/income-tax/TAX-21-advances-paid-to-date.md) | Advances paid to date | Product |
| [TAX-22](countries/cz/income-tax/TAX-22-current-balance-and-annual-shortfall.md) | Current balance and annual shortfall | Product |

## VAT and filings

| ID | Calculation | Status |
|---|---|---|
| [TAX-23](countries/cz/vat/TAX-23-vat-filing-document-selection.md) | VAT filing document selection | Verified |
| [TAX-24](countries/cz/vat/TAX-24-monthly-and-quarterly-vat-periods.md) | Monthly and quarterly VAT periods | Verified |
| [TAX-25](countries/cz/vat/TAX-25-vat-partner-region.md) | VAT partner region | Verified |
| [TAX-26](countries/cz/vat/TAX-26-vat-rate-bands.md) | VAT rate bands | Verified |
| [TAX-27](countries/cz/vat/TAX-27-vat-filing-exclusions.md) | VAT filing exclusions | Product |
| [TAX-28](countries/cz/vat/TAX-28-partial-vat-deduction.md) | Partial VAT deduction | Verified |
| [TAX-29](countries/cz/vat/TAX-29-ordinary-vat-sales.md) | Ordinary VAT sales | Verified |
| [TAX-30](countries/cz/vat/TAX-30-reverse-charge-sales.md) | Reverse-charge sales | Verified |
| [TAX-31](countries/cz/vat/TAX-31-reverse-charge-purchases.md) | Reverse-charge purchases | Verified |
| [TAX-32](countries/cz/vat/TAX-32-input-vat-return-lines.md) | Input VAT return lines | Verified |
| [TAX-33](countries/cz/vat/TAX-33-vat-return-line-rounding.md) | VAT return line rounding | Partial |
| [TAX-34](countries/cz/vat/TAX-34-vat-payable-or-refundable.md) | VAT payable or refundable | Verified |
| [TAX-35](countries/cz/vat/TAX-35-control-statement-detail-threshold.md) | Control statement detail threshold | Verified |
| [TAX-36](countries/cz/vat/TAX-36-reverse-charge-control-statement.md) | Reverse-charge control statement | Verified |
| [TAX-37](countries/cz/vat/TAX-37-eu-recapitulative-statement.md) | EU recapitulative statement | Partial |
| [TAX-38](countries/cz/vat/TAX-38-vat-overview-by-rate.md) | VAT overview by rate | Product |

## Currency, ISDOC and banking

| ID | Calculation | Status |
|---|---|---|
| [TAX-39](countries/cz/currency/TAX-39-cnb-rate-per-currency-unit.md) | ČNB rate per currency unit | Verified |
| [TAX-40](countries/cz/currency/TAX-40-invoice-conversion-into-local-currency.md) | Invoice conversion into local currency | Verified |
| [TAX-41](countries/cz/currency/TAX-41-advance-settlement-in-local-currency.md) | Advance settlement in local currency | Verified |
| [TAX-42](countries/cz/isdoc/TAX-42-isdoc-exchange-rate-units.md) | ISDOC exchange-rate units | Verified |
| [TAX-43](countries/cz/isdoc/TAX-43-isdoc-unit-price-reconstruction.md) | ISDOC unit price reconstruction | Product |
| [TAX-44](countries/cz/isdoc/TAX-44-isdoc-advance-allocation.md) | ISDOC advance allocation | Verified |
| [TAX-45](countries/cz/isdoc/TAX-45-isdoc-amount-payable.md) | ISDOC amount payable | Verified |
| [TAX-46](countries/cz/banking/TAX-46-czech-iban-construction.md) | Czech IBAN construction | Verified |
| [TAX-47](countries/cz/banking/TAX-47-czech-account-validation.md) | Czech account validation | Verified |
| [TAX-48](countries/cz/banking/TAX-48-qr-payment-amount.md) | QR payment amount | Verified |

## EET

| ID | Calculation | Status |
|---|---|---|
| [TAX-49](countries/cz/eet/TAX-49-eet-sale-amount.md) | EET sale amount | Verified |
| [TAX-50](countries/cz/eet/TAX-50-eet-reversal-amount.md) | EET reversal amount | Verified |
| [TAX-51](countries/cz/eet/TAX-51-eet-receipt-amount-and-time.md) | EET receipt amount and time | Verified |
| [TAX-52](countries/cz/eet/TAX-52-eet-delivery-attempts.md) | EET delivery attempts | Verified |
| [TAX-53](countries/cz/eet/TAX-53-eet-renewal-window.md) | EET renewal window and polling | Verified |
| [TAX-54](countries/cz/eet/TAX-54-eet-expiry-warning.md) | EET expiry warning | Product |
| [TAX-55](countries/cz/eet/TAX-55-abandoned-eet-sale-cleanup.md) | Abandoned EET sale cleanup | Product |

## Precision and signs in data exchange

| ID | Calculation | Status |
|---|---|---|
| [TAX-56](countries/cz/vat/TAX-56-epo-monetary-field-formatting.md) | EPO monetary field formatting | Verified |
| [TAX-57](countries/cz/isdoc/TAX-57-isdoc-unit-price-precision.md) | ISDOC unit price precision | Product |
| [TAX-58](countries/cz/isdoc/TAX-58-isdoc-credit-note-signs.md) | ISDOC credit note signs | Verified |

## Additional rules from the coverage review

| ID | Calculation | Status |
|---|---|---|
| [TAX-59](countries/cz/banking/TAX-59-qr-payment-message-length.md) | QR payment message length | Verified |
| [TAX-60](countries/cz/banking/TAX-60-qr-payment-account-and-currency-selection.md) | QR payment account and currency selection | Verified |
| [TAX-61](countries/cz/eet/TAX-61-eet-identifier-length-checks.md) | EET identifier length checks | Verified |
| [TAX-62](countries/cz/eet/TAX-62-eet-verification-payment.md) | EET verification payment | Verified |
| [TAX-63](countries/cz/eet/TAX-63-eet-certificate-upload-limits.md) | EET certificate upload limits | Product |
| [TAX-64](countries/cz/isdoc/TAX-64-isdoc-calendar-date-extraction.md) | ISDOC calendar date extraction | Verified |
| [TAX-65](countries/cz/isdoc/TAX-65-isdoc-payment-detail-selection.md) | ISDOC payment detail selection | Product |
| [TAX-66](countries/cz/income-tax/TAX-66-annual-secondary-activity-indicator.md) | Annual secondary activity indicator | Product |
| [TAX-67](countries/cz/eet/TAX-67-recent-eet-sales-selection.md) | Recent EET sales selection | Product |
| [TAX-68](countries/cz/vat/TAX-68-epo-date-formatting.md) | EPO date formatting | Verified |
| [TAX-69](countries/cz/vat/TAX-69-epo-address-fields.md) | EPO address fields | Verified |
| [TAX-70](countries/cz/vat/TAX-70-eu-invoice-notes.md) | EU invoice notes | Verified |
| [TAX-71](countries/cz/income-tax/TAX-71-expense-cost-ceiling.md) | Expense cost ceiling | Product |
| [TAX-72](countries/cz/vat/TAX-72-domestic-turnover-portion.md) | Domestic turnover portion | Product |

## Registration and statement periods

| ID | Calculation | Status |
|---|---|---|
| [CZ-01](countries/cz/vat/CZ-01-turnover-gauge-angle.md) | Turnover gauge angle | Product |
| [CZ-02](countries/cz/vat/CZ-02-vat-statement-quarter-grouping.md) | VAT statement quarter grouping | Product |
| [REP-20](countries/cz/vat/REP-20-annual-vat-turnover-source.md) | Annual VAT turnover source | Verified |
| [REP-21](countries/cz/vat/REP-21-turnover-after-reverse-charge.md) | Turnover after reverse charge | Verified |
| [REP-22](countries/cz/vat/REP-22-turnover-limit-progress.md) | Turnover limit progress | Verified |

## EPO field widths and numbering

| ID | Calculation | Status |
|---|---|---|
| [TAX-73](countries/cz/vat/TAX-73-control-statement-row-numbering.md) | Control statement row numbering | Verified |
| [TAX-74](countries/cz/vat/TAX-74-control-statement-aggregate-amount-width.md) | Control statement aggregate amount width | Verified |
| [TAX-75](countries/cz/vat/TAX-75-recapitulative-statement-row-numbering.md) | Recapitulative statement row numbering | Verified |

## Expression review, 24 December 2026

| ID | Calculation | Status |
|---|---|---|
| [TAX-76](countries/cz/vat/TAX-76-annual-vat-settlement.md) | Annual VAT deduction settlement | Verified |
