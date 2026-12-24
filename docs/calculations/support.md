# Amounts, dates and identifiers in shared services

These rows supplement the [document](documents.md), [tax](tax.md), [report](reports.md) and [operations](operations.md) registers. They describe code at `c569ad6`. A linked test illustrates the named behavior or surrounding workflow. See [test results](README.md) for what ran. The numerical examples describe implementation choices. For legal and format comparisons see [Czechia](cz.md).

## Monetary precision and document output

| ID | Calculation | Status |
|---|---|---|
| [SUP-01](shared/services/SUP-01-currency-inheritance-in-arithmetic.md) | Currency inheritance in arithmetic | Product |
| [SUP-02](shared/services/SUP-02-precision-at-equal-limits.md) | Precision at equal limits | Product |
| [SUP-03](shared/services/SUP-03-pricing-regime-fallback.md) | Pricing regime fallback | Product |
| [SUP-04](shared/services/SUP-04-document-unit-lookup.md) | Document unit lookup | Product |
| [SUP-05](shared/services/SUP-05-printed-line-detail.md) | Printed line detail | Product |
| [SUP-06](shared/services/SUP-06-localized-number-formatting.md) | Localized number formatting | Product |
| [SUP-07](shared/services/SUP-07-amount-spelling.md) | Amount spelling | Product |
| [SUP-08](shared/services/SUP-08-print-foreground-color.md) | Print foreground color | Product |
| [SUP-09](shared/services/SUP-09-invoice-theme-sample.md) | Invoice theme sample | Product |
| [SUP-10](shared/services/SUP-10-pdf-filename-construction.md) | PDF filename construction | Product |
| [SUP-11](shared/services/SUP-11-payment-code-priority.md) | Payment code priority | Verified |
| [SUP-12](shared/services/SUP-12-payment-reference-limits.md) | Payment reference limits | Verified |

## Bank statement and spreadsheet conversions

| ID | Calculation | Status |
|---|---|---|
| [SUP-13](shared/services/SUP-13-statement-column-detection.md) | Statement column detection | Product |
| [SUP-14](shared/services/SUP-14-statement-number-normalization.md) | Statement number normalization | Product |
| [SUP-15](shared/services/SUP-15-statement-date-and-row-handling.md) | Statement date and row handling | Product |
| [SUP-16](shared/services/SUP-16-csv-movement-identity.md) | CSV movement identity | Product |
| [SUP-17](shared/services/SUP-17-gpc-movement-identity-and-account.md) | GPC movement identity and account | Product |
| [SUP-18](shared/services/SUP-18-spreadsheet-row-mapping.md) | Spreadsheet row mapping | Product |
| [SUP-19](shared/services/SUP-19-spreadsheet-numeric-styles.md) | Spreadsheet numeric styles | Product |
| [SUP-20](shared/services/SUP-20-spreadsheet-cell-coordinates.md) | Spreadsheet cell coordinates | Product |

## Schedules, numbers and communications

| ID | Calculation | Status |
|---|---|---|
| [SUP-21](shared/services/SUP-21-number-format-examples.md) | Number format examples | Product |
| [SUP-22](shared/services/SUP-22-existing-document-number-parsing.md) | Existing document number parsing | Product |
| [SUP-23](shared/services/SUP-23-occurrence-anchors-and-month-ends.md) | Occurrence anchors and month ends | Product |
| [SUP-24](shared/services/SUP-24-local-email-sending-window.md) | Local email sending window | Product |
| [SUP-25](shared/services/SUP-25-email-retry-delay.md) | Email retry delay | Product |
| [SUP-26](shared/services/SUP-26-webhook-retry-delay.md) | Webhook retry delay | Product |
| [SUP-27](shared/services/SUP-27-email-recipient-count.md) | Email recipient count | Product |
| [SUP-28](shared/services/SUP-28-smtp-connection-defaults.md) | SMTP connection defaults | Product |
| [SUP-29](shared/services/SUP-29-unpaired-payment-direction.md) | Unpaired payment direction | Product |
| [SUP-30](shared/services/SUP-30-ares-lookup-formatting.md) | ARES lookup formatting | Product |
| [SUP-31](shared/services/SUP-31-vat-number-normalization.md) | VAT number normalization | Product |

## Czech taxes, filings and EET

| ID | Calculation | Status |
|---|---|---|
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

## ISDOC import and export

| ID | Calculation | Status |
|---|---|---|
| [SUP-43](countries/cz/isdoc/SUP-43-isdoc-currency-and-total-selection.md) | ISDOC currency and total selection | Verified |
| [SUP-44](countries/cz/isdoc/SUP-44-isdoc-foreign-line-recovery.md) | ISDOC foreign line recovery | Product |
| [SUP-45](countries/cz/isdoc/SUP-45-isdoc-tax-and-unit-defaults.md) | ISDOC tax and unit defaults | Verified |
| [SUP-46](countries/cz/isdoc/SUP-46-isdoc-export-currency-fields.md) | ISDOC export currency fields | Verified |
| [SUP-47](countries/cz/isdoc/SUP-47-isdoc-document-identity.md) | ISDOC document identity | Verified |
| [SUP-48](countries/cz/isdoc/SUP-48-isdoc-line-rates-and-unit-prices.md) | ISDOC line rates and unit prices | Verified |
| [SUP-49](countries/cz/isdoc/SUP-49-isdoc-credit-note-signs.md) | ISDOC credit note signs | Verified |
| [SUP-50](countries/cz/isdoc/SUP-50-isdoc-local-totals-after-advances.md) | ISDOC local totals after advances | Verified |
| [SUP-51](countries/cz/isdoc/SUP-51-isdoc-payment-instructions.md) | ISDOC payment instructions | Verified |

## Reporting branches

| ID | Calculation | Status |
|---|---|---|
| [SUP-52](shared/services/SUP-52-report-query-windows.md) | Report query windows | Product |
| [SUP-53](shared/services/SUP-53-adjacent-payment-aggregation.md) | Adjacent payment aggregation | Product |
| [SUP-54](shared/services/SUP-54-tag-and-document-order.md) | Tag and document order | Product |
| [SUP-55](shared/services/SUP-55-ranking-ties-and-limits.md) | Ranking ties and limits | Product |
| [SUP-56](shared/services/SUP-56-missing-versus-zero-plan-adjustment.md) | Missing versus zero plan adjustment | Product |
| [SUP-57](shared/services/SUP-57-cash-flow-interval-rounding.md) | Cash flow interval rounding | Product |
| [SUP-58](shared/services/SUP-58-inventory-period-filters.md) | Inventory period filters | Product |
| [SUP-59](shared/services/SUP-59-recurring-report-keys-and-counts.md) | Recurring report keys and counts | Product |

## Feed serialization

| ID | Calculation | Status |
|---|---|---|
| [SUP-60](shared/services/SUP-60-rss-character-ranges.md) | RSS character ranges | Verified |

## Expression review, 24 December 2026

| ID | Calculation | Status |
|---|---|---|
| [SUP-61](shared/services/SUP-61-qr-module-runs.md) | Payment QR module runs | Product |
