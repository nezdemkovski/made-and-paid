# Czechia

[Calculation register](README.md) · [Tax formulas and tests](tax.md)

The issuer's permanent country selects the [Czech module](../../support/tax/countries/cz/cz.go#L58). All amounts here are CZK. The review dated 23 December 2026 covers the periods in each row. Check the legislation in force for the transaction date before applying a result to another period.

[All Czech rules](#all-czech-rules) · [Current discrepancies](#current-discrepancies) · [Scenario audit](combination-audit.md) · [Evidence and remaining questions](audit.md)

| Review | Cases to check first |
|---|---|
| [Income tax and insurance](cz-income.md) | Interest on consecutive loans, the 2027 EET credit, sickness benefit months, partial years and monthly flat-tax payments |
| [VAT filings and registration](cz-vat.md) | Turnover exclusions and thresholds, input VAT timing, control statement period, place of supply, export box and address limits |
| [Currency, formats and EET](cz-formats.md) | Non-tax ISDOC lines, QR message truncation, advance settlements and first transmissions after a local failure |
| [Shared formulas in Czech transactions](cz-shared.md) | Cash vouchers, payment receipts, exemption classification, rate changes and supply dates |

## DPH

The [Financial Administration's registration guidance](https://financnisprava.gov.cz/cs/financni-sprava/novinky/novinky-2025/informace-ke-zmenam-v-platcovstvi-dph-2025) gives thresholds of 2,000,000 and 2,536,500 CZK. Both apply on strict exceedance. Existing saved amounts can differ from these defaults.

| ID | Calculation | Status |
|---|---|---|
| [REP-20](countries/cz/vat/REP-20-annual-vat-turnover-source.md) | Annual VAT turnover source | Verified |
| [REP-21](countries/cz/vat/REP-21-turnover-after-reverse-charge.md) | Turnover after reverse charge | Verified |
| [REP-22](countries/cz/vat/REP-22-turnover-limit-progress.md) | Turnover limit progress | Verified |
| [CZ-01](countries/cz/vat/CZ-01-turnover-gauge-angle.md) | Turnover gauge angle | Product |
| [CZ-02](countries/cz/vat/CZ-02-vat-statement-quarter-grouping.md) | VAT statement quarter grouping | Product |

See the [turnover scenario](../../tests/feature/reports_test.go#L274) and [reverse-charge test](../../support/tax/reports/turnover_test.go#L5).

**Input check for REP-22 and WEB-29.** The [browser scenario](../../tests/e2e/tests/reports.spec.ts) saves and reloads the second threshold at 2,536,500.

## Additional implementation details

The second pass traced the following dependencies. The original legal statuses cover only the scenarios stated in the review tables.

- [Tax inputs and precision](backend.md) MOD-05–07 and MOD-22 cover Czech reference migration, tax form limits, stored totals and flat-rate choices.
- [Actions](actions.md) ACT-25, ACT-34, ACT-45 and ACT-51 cover spouse months, EET reminders, spreadsheet rounding and VAT issue counts.
- [Income, VAT and EET helpers](support.md#czech-taxes-filings-and-eet) SUP-32–42 and [ISDOC adapters](support.md#isdoc-import-and-export) SUP-43–51 expose additional defaults and rounding boundaries.
- [Browser inputs](frontend.md#dates-scheduling-and-tax-forms) WEB-27–29 cover advance prefills, deduction inputs and turnover controls.

## Flat-rate payments

[Income Taxes Act § 38lk](https://www.zakonyprolidi.cz/cs/1992-586#p38lk) sets a monthly period. The [Financial Administration tables](https://financnisprava.gov.cz/cs/dane/dane/dan-z-prijmu/pausalni-dan/informace-k-institutu-pausalni-dane-pro-rok) agree with the [monthly components](../../support/tax/countries/cz/incometax/constants.go#L64) for TAX-18–19. The following order matches storage.

| Year and band | Pension + health + income tax | Monthly total |
|---|---|---:|
| 2025 I | 5,473 + 3,143 + 100 | 8,716 |
| 2026 I after recalculation | 5,756 + 3,306 + 100 | 9,162 |
| 2027 I | 6,073 + 3,488 + 100 | 9,661 |
| 2027 I with EET OFF | 6,073 + 3,488 + 1,500 | 11,061 |
| 2025–27 II | 8,191 + 3,591 + 4,963 | 16,745 |
| 2025–27 III | 12,527 + 5,292 + 9,320 | 27,139 |

The July 2026 change applied retrospectively. Six payments of 9,984 create an overpayment of 6 × (9,984 − 9,162) = 4,932. The [current balance](countries/cz/income-tax/TAX-22-current-balance-and-annual-shortfall.md) shows a surplus when these payments are entered. The annual shortfall stops at zero. Allocation by the tax authority is outside the estimate. The 2027 amounts are prospective.

## Shared inputs

[Document](documents.md) rules DOC-19 and DOC-30 use TAX-39–41 for local amounts and exchange rates. ISDOC uses TAX-42–45 and TAX-57–58. [Bank](operations.md) rule BANK-07 supplies DOC-31 with a [1.99 tolerance for CZK](../../support/tax/countries/cz/cz.go#L64). NUM-03 extracts up to ten digits. These last two choices are product settings.

## Current discrepancies

The DPHKH1 export now omits oversized optional [row numbers](countries/cz/vat/TAX-73-control-statement-row-numbering.md) and rejects oversized [amounts](countries/cz/vat/TAX-74-control-statement-aggregate-amount-width.md) before generating XML.

Three interpretation questions remain after the [EU and Czech filing review](vat-audit.md#eu-and-czech-filing-review). The exports are covered by regression tests. The official instructions do not fully specify these boundaries. Check the affected return in EPO before filing.

- SUP-40 now covers only the unresolved flag for a nonzero adjustment alone on line 53 or 60. [EPO test mode](vat-audit.md#epo-test-mode) resolved empty rounded sections.
- TAX-33 covers negative amounts exactly halfway between whole crowns.
- TAX-37 covers credit counts and groups that net to zero. Goods adjustments now use the buyer notification period when supplied.

| ID | Calculation | Status |
|---|---|---|
| [SUP-40](countries/cz/vat/SUP-40-epo-return-presence-flags.md) | EPO return presence flags | Partial |
| [TAX-33](countries/cz/vat/TAX-33-vat-return-line-rounding.md) | VAT return line rounding | Partial |
| [TAX-37](countries/cz/vat/TAX-37-eu-recapitulative-statement.md) | EU recapitulative statement | Partial |

## All Czech rules

| ID | Calculation | Status |
|---|---|---|
| [ACT-25](countries/cz/income-tax/ACT-25-spouse-deduction-months.md) | Spouse deduction months | Verified |
| [ACT-34](countries/cz/eet/ACT-34-eet-waiting-tasks.md) | EET waiting tasks | Product |
| [ACT-51](countries/cz/vat/ACT-51-vat-issue-counts.md) | VAT issue counts | Product |
| [CZ-01](countries/cz/vat/CZ-01-turnover-gauge-angle.md) | Turnover gauge angle | Product |
| [CZ-02](countries/cz/vat/CZ-02-vat-statement-quarter-grouping.md) | VAT statement quarter grouping | Product |
| [MOD-05](countries/cz/banking/MOD-05-historical-czech-payment-references.md) | Historical Czech payment references | Product |
| [MOD-06](countries/cz/income-tax/MOD-06-tax-form-boundaries.md) | Tax form boundaries | Product |
| [MOD-07](countries/cz/eet/MOD-07-czech-tax-amount-storage.md) | Czech tax amount storage | Product |
| [MOD-22](countries/cz/income-tax/MOD-22-czech-expense-percentage-choices.md) | Czech expense percentage choices | Verified |
| [OPS-21](countries/cz/currency/OPS-21-exchange-feed-timeout.md) | Exchange feed timeout | Product |
| [OPS-22](countries/cz/eet/OPS-22-certificate-request-timeout.md) | Certificate request timeout | Product |
| [OPS-23](countries/cz/eet/OPS-23-sale-delivery-job-timeout.md) | Sale delivery job timeout | Product |
| [REP-20](countries/cz/vat/REP-20-annual-vat-turnover-source.md) | Annual VAT turnover source | Verified |
| [REP-21](countries/cz/vat/REP-21-turnover-after-reverse-charge.md) | Turnover after reverse charge | Verified |
| [REP-22](countries/cz/vat/REP-22-turnover-limit-progress.md) | Turnover limit progress | Verified |
| [SUP-32](countries/cz/income-tax/SUP-32-current-and-annual-estimate-inputs.md) | Current and annual estimate inputs | Product |
| [SUP-33](countries/cz/income-tax/SUP-33-signed-deduction-inputs.md) | Signed deduction inputs | Product |
| [SUP-34](countries/cz/income-tax/SUP-34-percentage-expense-caps.md) | Percentage expense caps | Verified |
| [SUP-35](countries/cz/income-tax/SUP-35-flat-tax-band-amounts.md) | Flat-tax band amounts | Verified |
| [SUP-36](countries/cz/income-tax/SUP-36-social-advance-prefill-periods.md) | Social advance prefill periods | Verified |
| [SUP-37](countries/cz/vat/SUP-37-vat-filing-issue-priority.md) | VAT filing issue priority | Product |
| [SUP-38](countries/cz/vat/SUP-38-eu-vat-grouping-key.md) | EU VAT grouping key | Verified |
| [SUP-39](countries/cz/vat/SUP-39-proportional-purchase-reporting.md) | Proportional purchase reporting | Verified |
| [SUP-40](countries/cz/vat/SUP-40-epo-return-presence-flags.md) | EPO return presence flags | Partial |
| [SUP-41](countries/cz/vat/SUP-41-epo-filer-field-limits.md) | EPO filer field limits | Verified |
| [SUP-42](countries/cz/eet/SUP-42-eet-timing-boundaries.md) | EET timing boundaries | Verified |
| [SUP-43](countries/cz/isdoc/SUP-43-isdoc-currency-and-total-selection.md) | ISDOC currency and total selection | Verified |
| [SUP-44](countries/cz/isdoc/SUP-44-isdoc-foreign-line-recovery.md) | ISDOC foreign line recovery | Product |
| [SUP-45](countries/cz/isdoc/SUP-45-isdoc-tax-and-unit-defaults.md) | ISDOC tax and unit defaults | Verified |
| [SUP-46](countries/cz/isdoc/SUP-46-isdoc-export-currency-fields.md) | ISDOC export currency fields | Verified |
| [SUP-47](countries/cz/isdoc/SUP-47-isdoc-document-identity.md) | ISDOC document identity | Verified |
| [SUP-48](countries/cz/isdoc/SUP-48-isdoc-line-rates-and-unit-prices.md) | ISDOC line rates and unit prices | Verified |
| [SUP-49](countries/cz/isdoc/SUP-49-isdoc-credit-note-signs.md) | ISDOC credit note signs | Verified |
| [SUP-50](countries/cz/isdoc/SUP-50-isdoc-local-totals-after-advances.md) | ISDOC local totals after advances | Verified |
| [SUP-51](countries/cz/isdoc/SUP-51-isdoc-payment-instructions.md) | ISDOC payment instructions | Verified |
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
| [TAX-49](countries/cz/eet/TAX-49-eet-sale-amount.md) | EET sale amount | Verified |
| [TAX-50](countries/cz/eet/TAX-50-eet-reversal-amount.md) | EET reversal amount | Verified |
| [TAX-51](countries/cz/eet/TAX-51-eet-receipt-amount-and-time.md) | EET receipt amount and time | Verified |
| [TAX-52](countries/cz/eet/TAX-52-eet-delivery-attempts.md) | EET delivery attempts | Verified |
| [TAX-53](countries/cz/eet/TAX-53-eet-renewal-window.md) | EET renewal window | Verified |
| [TAX-54](countries/cz/eet/TAX-54-eet-expiry-warning.md) | EET expiry warning | Product |
| [TAX-55](countries/cz/eet/TAX-55-abandoned-eet-sale-cleanup.md) | Abandoned EET sale cleanup | Product |
| [TAX-56](countries/cz/vat/TAX-56-epo-monetary-field-formatting.md) | EPO monetary field formatting | Verified |
| [TAX-57](countries/cz/isdoc/TAX-57-isdoc-unit-price-precision.md) | ISDOC unit price precision | Product |
| [TAX-58](countries/cz/isdoc/TAX-58-isdoc-credit-note-signs.md) | ISDOC credit note signs | Verified |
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
| [WEB-27](countries/cz/income-tax/WEB-27-advance-payment-prefill.md) | Advance payment prefill | Verified |
| [WEB-28](countries/cz/income-tax/WEB-28-deduction-input-limits.md) | Deduction input limits | Product |
| [WEB-29](countries/cz/vat/WEB-29-turnover-threshold-controls.md) | Turnover threshold controls | Verified |
| [TAX-73](countries/cz/vat/TAX-73-control-statement-row-numbering.md) | Control statement row numbering | Verified |
| [TAX-74](countries/cz/vat/TAX-74-control-statement-aggregate-amount-width.md) | Control statement aggregate amount width | Verified |
| [TAX-75](countries/cz/vat/TAX-75-recapitulative-statement-row-numbering.md) | Recapitulative statement row numbering | Verified |
| [TAX-76](countries/cz/vat/TAX-76-annual-vat-settlement.md) | Annual VAT deduction settlement | Verified |
