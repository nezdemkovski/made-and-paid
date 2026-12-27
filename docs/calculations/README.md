# Made & Paid calculation register

The source review on 23 December 2026 at `c569ad6` initially identified **433 entries**. The first pass described 183. A second pass added 250, including individual branches of existing formulas, input limits, counters, display logic and background job timing. Several entries can describe one workflow. The coverage review added 55 more. The file-by-file review added three more. The [follow-up source review](reviews.md#follow-up-source-review-on-24-december-2026) separated nine more rules. The [calculation and output trace](reviews.md#calculation-and-output-trace-on-24-december-2026) added 31. The [expression review](reviews.md#expression-review-and-corrections-on-24-december-2026) added 34. The register now contains **614 rules**, including 452 shared, 114 Czech and 48 German rules.

[All rules by ID](#all-rules) · [Czechia](cz.md) · [Germany](de.md) · [Financial SQL](sql.md) · [Scenario audit](combination-audit.md) · [Audit findings](audit.md) · [File-by-file review](recheck.md) · [Review history](reviews.md)

Each ID has its own page. Start with [tax-inclusive line bases](shared/documents/DOC-14-tax-inclusive-line-bases.md) for a shared formula or [turnover limit progress](countries/cz/vat/REP-22-turnover-limit-progress.md) for a Czech rule.

Across all 614 pages, **128** are verified for their stated scope, **11** are partial, **0** retain a demonstrated mismatch and **475** describe product choices. See the [German evidence requirements](de.md#cases-requiring-transaction-evidence), [Czech open cases](cz.md#current-discrepancies) and [scenario corrections](reviews.md#scenario-corrections).

## Shared calculations

| Register | Rules | What it covers |
|---|---:|---|
| [Documents and payments](documents.md) | 57 | Precision, rates, lines, discounts, VAT, corrections, advances, payments, printing and exchange |
| [Reports and inventory](reports.md) | 67 | Periods, income, expenses, plans, forecasts, contacts, deals and stock valuation |
| [Banking and schedules](operations.md) | 37 | Imports, balances, numbering, recurring dates, reminders, counters and chart calculations |

## Additional rules found by following the code

| Register | Entries | Examples |
|---|---:|---|
| [Application actions](actions.md) | 100 | Billing changes, contact merges, list filters, cash vouchers, scheduled mail, XLSX exports and imports |
| [Shared services and country adapters](support.md) | 61 | Precision, rounding, bank parsing, tax schedules, filing fields, ISDOC and reporting branches |
| [Models, storage and request handling](backend.md) | 60 | Model and request rules, service timeouts and background jobs |
| [Browser and templates](frontend.md) | 103 | Decimal parsing, rates, input bounds, date selection, chart scales, totals displayed and document layout |

## Finding a calculation in code

The [24 December refactor](reviews.md#financial-calculation-refactor--24-december-2026) kept the existing package imports and separated calculation steps within each package. Use the rule page for the decision, the implementation link for the function and the tests for executable examples.

| Task | Entry point | Focused calculation |
|---|---|---|
| Report a payment | [Payment query](../../support/reportquery/payments.go) and [mapping](../../actions/report_payments.go) | [VAT allocation](../../support/tax/reports/payments.go) and [unrecoverable VAT](../../support/tax/reports/payment_cost.go) |
| Compare periods | [Year report](../../support/tax/reports/year.go) | [Period detail](../../support/tax/reports/period_report.go) and [tag shares](../../support/tax/reports/tag_shares.go) |
| Calculate a document | [Document calculation](../../support/documents/calculate.go) | [Lines](../../support/tax/documents/lines.go), [currency](../../support/tax/documents/currency.go) and [advance allocation](../../support/documents/advances.go) |
| Value stock | [Movement processing](../../support/tax/inventory/inventory.go) | [Moving average and issue cost](../../support/tax/inventory/valuation.go) |
| Estimate Czech income tax | [Annual estimate](../../support/tax/countries/cz/incometax/incometax.go) | [Year selection](../../support/tax/countries/cz/incometax/constants.go), [deductions](../../support/tax/countries/cz/incometax/deductions.go), [credits](../../support/tax/countries/cz/incometax/credits.go) and [insurance](../../support/tax/countries/cz/incometax/insurance.go) |
| Prepare Czech VAT filings | [VAT computation](../../support/tax/countries/cz/vat/vat.go) | [Return](../../support/tax/countries/cz/vat/return.go), [control statement](../../support/tax/countries/cz/vat/control_statement.go), [recapitulative statement](../../support/tax/countries/cz/vat/recapitulative.go) and [EPO output](../../support/tax/countries/cz/vat/epo.go) |

## Source coverage

Run `node scripts/calculations.mjs --inventory` from the repository root for a tab-separated list of paths and rule IDs or [exclusion reasons](exclusions.tsv). To inspect a result, find its ID in the tables above or in the country register. The table includes the follow-up review. The inventory is a navigation aid for manual reviews.

| Source group | Files screened | Direct links | No separate rule recorded |
|---|---:|---:|---:|
| Go application actions | 161 | 133 | 28 |
| Go support packages | 174 | 163 | 11 |
| Other Go including migrations and handlers | 442 | 148 | 294 |
| Browser JS, TypeScript, templates and CSS | 571 | 232 | 339 |
| Total | 1,348 | 676 | 672 |

The screen covered Go files except those under `tests/` or `.railway/` and those ending in `_test.go`. It also covered JS, TS, TSX, HTML, TXT and CSS in `resources/`. SQL embedded in Go was included. Test helpers and factories within those paths are classified separately from production logic. JSON catalogs, static assets, test data, external libraries, deployment and build tools are outside this source count.

We searched for arithmetic, aggregations, date offsets, precision, quantity and amount conversions, counters and limits, then inspected candidate implementations. A direct link identifies at least one rule in the file. An exclusion can mean the file only calls an existing calculation or that the scan found no independent rule. Neither proves all branches have been traced. Revisit the exclusion when adding logic to an existing file.

## Country reviews

The issuer's permanent country determines which local rules apply. Keep shared arithmetic in the tables above. Record local inputs, exceptions, effective periods and sources in the country review.

See [invoice email attachments](countries/de/einvoicing/DE-27-invoice-email-attachments.md) for attachment precedence, MCP approval of document and file content, sender checks and validation failures. The [German index](de.md) covers 48 rules for German invoicing, VAT, banking, exchange rates, DATEV and Anlage EÜR.

The [Czech index](cz.md) covers 114 country-specific rules across the application. The original review below covered 58 tax and exchange rules plus three registration turnover rules. These historical figures precede the [follow-up audit](audit.md). For later reviews use the status on each linked page. [Shared formulas applied to Czech transactions](cz-shared.md) are reviewed separately to avoid counting the same rule twice.

| Initial review | Verified | Partial | Mismatch | Product |
|---|---:|---:|---:|---:|
| [Income tax and insurance](cz-income.md) | 8 | 8 | 2 | 4 |
| [VAT and registration](cz-vat.md) | 1 | 12 | 5 | 2 |
| [Currency, formats and EET](cz-formats.md) | 5 | 9 | 1 | 4 |
| Total | 14 | 29 | 8 | 10 |

Start with the [current discrepancies](cz.md#current-discrepancies). Each linked page lists the applicable period and the inputs that determine the result.

## Reading the evidence

- **Code reviewed** records the source revision inspected. A test link identifies a related scenario. It does not show that the scenario ran or that the expected value follows the law.
- **Verified** means the stated parameter or calculation agrees with the cited authority for the stated period by inspection. **Partial** means only part of the rule was established. **Mismatch** identifies a counterexample. **Unverified** leaves the comparison open.
- **Product** describes a design choice or presentation rule. A fiscal or legal conclusion requires independent evidence.

The initial checks passed in 22 Go packages with cached test results disabled. The Peppol package had no tests of its own.

```sh
go test -count=1 ./support/tax/... ./support/money ./support/documents ./support/recurrence ./support/numbering ./support/statements
```

The [regressions](combination-audit.md) include direct calculations, HTTP tests with PostgreSQL, generated XML and browser workflows. Live filing acceptance, bank execution and EET delivery remain outside the test environment.

See [how to change a calculation](../../CONTRIBUTING.md#calculation-changes) and the [review history](reviews.md) for subsequent results.

## All rules

Each linked page has a worked example and an edge case. Examples are desk calculations unless the page records a run. A shared rule with a Czech legal assessment is verified only for its stated scope.

| ID | Calculation | Status |
|---|---|---|
| [ACT-01](shared/actions/ACT-01-billing-update-preview.md) | Billing update preview | Product |
| [ACT-02](shared/actions/ACT-02-applied-billing-updates.md) | Applied billing updates | Product |
| [ACT-03](shared/actions/ACT-03-contact-merge-impact.md) | Contact merge impact | Product |
| [ACT-04](shared/actions/ACT-04-document-facet-counts.md) | Document facet counts | Product |
| [ACT-05](shared/actions/ACT-05-document-tag-counts.md) | Document tag counts | Product |
| [ACT-06](shared/actions/ACT-06-contact-filter-ranking.md) | Contact filter ranking | Product |
| [ACT-07](shared/actions/ACT-07-payment-filter-boundaries.md) | Payment filter boundaries | Product |
| [ACT-08](shared/actions/ACT-08-status-filter-cutoffs.md) | Status filter cutoffs | Product |
| [ACT-09](shared/actions/ACT-09-tag-usage-by-document-type.md) | Tag usage by document type | Product |
| [ACT-10](shared/actions/ACT-10-next-tag-color.md) | Next tag color | Product |
| [ACT-11](shared/actions/ACT-11-pipeline-utilization.md) | Pipeline utilization | Product |
| [ACT-12](shared/actions/ACT-12-contact-preview-limits.md) | Contact preview limits | Product |
| [ACT-13](shared/actions/ACT-13-quick-search-limits.md) | Quick search limits | Product |
| [ACT-14](shared/actions/ACT-14-bulk-selection-cardinality.md) | Bulk selection cardinality | Product |
| [ACT-15](shared/actions/ACT-15-bulk-tag-replacement.md) | Bulk tag replacement | Product |
| [ACT-16](shared/actions/ACT-16-expense-cash-voucher.md) | Expense cash voucher | Verified |
| [ACT-17](shared/actions/ACT-17-invoice-cash-receipt.md) | Invoice cash receipt | Verified |
| [ACT-18](shared/actions/ACT-18-bulk-payment-date.md) | Bulk payment date | Product |
| [ACT-19](shared/actions/ACT-19-ledger-movement-amount.md) | Ledger movement amount | Product |
| [ACT-20](shared/actions/ACT-20-ledger-deletion-eligibility.md) | Ledger deletion eligibility | Product |
| [ACT-21](shared/actions/ACT-21-statement-preview-and-candidate-order.md) | Statement preview and candidate order | Product |
| [ACT-22](shared/actions/ACT-22-invoice-settlement-after-edits.md) | Invoice settlement after edits | Product |
| [ACT-23](shared/actions/ACT-23-expense-settlement-after-edits.md) | Expense settlement after edits | Product |
| [ACT-24](shared/actions/ACT-24-default-vat-selection.md) | Default VAT selection | Product |
| [ACT-25](countries/cz/income-tax/ACT-25-spouse-deduction-months.md) | Spouse deduction months | Verified |
| [ACT-26](shared/actions/ACT-26-recurring-expense-payment-term.md) | Recurring expense payment term | Product |
| [ACT-27](shared/actions/ACT-27-rescheduled-expense-index.md) | Rescheduled expense index | Product |
| [ACT-28](shared/actions/ACT-28-invoice-schedule-realignment.md) | Invoice schedule realignment | Product |
| [ACT-29](shared/actions/ACT-29-due-work-across-time-zones.md) | Due work across time zones | Product |
| [ACT-30](shared/actions/ACT-30-recurring-invoice-forecast.md) | Recurring invoice forecast | Product |
| [ACT-31](shared/actions/ACT-31-recurring-expense-forecast.md) | Recurring expense forecast | Product |
| [ACT-32](shared/actions/ACT-32-deal-reminder-cutoff.md) | Deal reminder cutoff | Product |
| [ACT-33](shared/actions/ACT-33-task-and-movement-badges.md) | Task and movement badges | Product |
| [ACT-34](countries/cz/eet/ACT-34-eet-waiting-tasks.md) | EET waiting tasks | Product |
| [ACT-35](shared/actions/ACT-35-digest-eligibility.md) | Digest eligibility | Product |
| [ACT-36](shared/actions/ACT-36-daily-digest-window.md) | Daily digest window | Product |
| [ACT-37](shared/actions/ACT-37-monthly-summary-eligibility.md) | Monthly summary eligibility | Product |
| [ACT-38](shared/actions/ACT-38-monthly-summary-amounts.md) | Monthly summary amounts | Product |
| [ACT-39](shared/actions/ACT-39-report-and-export-year-choices.md) | Report and export year choices | Product |
| [ACT-40](shared/actions/ACT-40-export-selection.md) | Export selection | Product |
| [ACT-41](shared/actions/ACT-41-attachment-archive-coverage.md) | Attachment archive coverage | Product |
| [ACT-42](shared/actions/ACT-42-archive-name-collisions.md) | Archive name collisions | Product |
| [ACT-43](shared/actions/ACT-43-document-export-amounts.md) | Document export amounts | Product |
| [ACT-44](shared/actions/ACT-44-annual-spreadsheet-percentages.md) | Annual spreadsheet percentages | Product |
| [ACT-45](shared/actions/ACT-45-vat-workbook-zero-handling.md) | VAT workbook zero handling | Product |
| [ACT-46](shared/actions/ACT-46-expense-schedule-workbook.md) | Expense schedule workbook | Product |
| [ACT-47](shared/actions/ACT-47-import-row-positions-and-counts.md) | Import row positions and counts | Product |
| [ACT-48](shared/actions/ACT-48-inbox-capacity.md) | Inbox capacity | Product |
| [ACT-49](shared/actions/ACT-49-attachment-size-limits.md) | Attachment size limits | Product |
| [ACT-50](shared/actions/ACT-50-recent-draft-ordering.md) | Recent draft ordering | Product |
| [ACT-51](countries/cz/vat/ACT-51-vat-issue-counts.md) | VAT issue counts | Product |
| [ACT-52](shared/actions/ACT-52-overdue-webhook-scan.md) | Overdue webhook scan | Product |
| [ACT-53](shared/actions/ACT-53-webhook-retry-time.md) | Webhook retry time | Product |
| [ACT-54](shared/actions/ACT-54-automatic-email-retries.md) | Automatic email retries | Product |
| [ACT-55](shared/actions/ACT-55-autosaved-draft-expiry.md) | Autosaved draft expiry | Product |
| [ACT-56](shared/actions/ACT-56-trash-and-webhook-retention.md) | Trash and webhook retention | Product |
| [ACT-57](shared/actions/ACT-57-orphan-file-cleanup.md) | Orphan file cleanup | Product |
| [ACT-58](shared/actions/ACT-58-export-expiry.md) | Export expiry | Product |
| [ACT-59](shared/actions/ACT-59-ownership-limits.md) | Ownership limits | Product |
| [ACT-60](shared/actions/ACT-60-token-and-approval-expiry.md) | Token and approval expiry | Product |
| [ACT-61](shared/actions/ACT-61-offline-access-removal.md) | Offline access removal | Product |
| [ACT-62](shared/actions/ACT-62-mcp-activity-history.md) | MCP activity history | Product |
| [ACT-63](shared/actions/ACT-63-mcp-page-bounds.md) | MCP page bounds | Product |
| [ACT-64](shared/actions/ACT-64-inventory-reference-count.md) | Inventory reference count | Product |
| [ACT-65](shared/actions/ACT-65-task-scan-revision.md) | Task scan revision | Product |
| [ACT-66](shared/actions/ACT-66-mcp-deal-amount-and-rate-precision.md) | MCP deal amount and rate precision | Product |
| [ACT-67](shared/actions/ACT-67-mcp-payment-preview-amount-selection.md) | MCP payment preview amount selection | Product |
| [ACT-68](shared/actions/ACT-68-mcp-delivery-timing-preview.md) | MCP delivery timing preview | Product |
| [ACT-69](shared/actions/ACT-69-new-expense-date-and-quantity-defaults.md) | New expense date and quantity defaults | Product |
| [ACT-70](shared/actions/ACT-70-contact-payment-term-limits.md) | Contact payment term limits | Product |
| [ACT-71](shared/actions/ACT-71-inventory-movement-calendar-filters.md) | Inventory movement calendar filters | Product |
| [ACT-72](shared/actions/ACT-72-public-invoice-history-size.md) | Public invoice history size | Product |
| [ACT-73](shared/actions/ACT-73-mcp-document-number-filters.md) | MCP document number filters | Product |
| [ACT-74](shared/actions/ACT-74-mcp-contact-query-length.md) | MCP contact query length | Product |
| [ACT-75](shared/actions/ACT-75-party-identifier-byte-limit.md) | Party identifier byte limit | Product |
| [ACT-76](shared/actions/ACT-76-document-address-override-limits.md) | Document address override limits | Product |
| [ACT-77](shared/actions/ACT-77-document-line-patch-limits.md) | Document line patch limits | Product |
| [ACT-78](shared/actions/ACT-78-document-email-override-limits.md) | Document email override limits | Product |
| [ACT-79](shared/actions/ACT-79-number-series-pattern-length.md) | Number series pattern length | Product |
| [ACT-80](shared/actions/ACT-80-merged-contact-payment-terms.md) | Merged contact payment terms | Product |
| [ACT-81](shared/actions/ACT-81-estimate-line-and-exchange-rate-defaults.md) | Estimate line and exchange rate defaults | Product |
| [ACT-82](shared/actions/ACT-82-mcp-document-source-count.md) | MCP document source count | Product |
| [ACT-83](shared/actions/ACT-83-api-credential-name-length.md) | API credential name length | Product |
| [ACT-84](shared/actions/ACT-84-bank-and-cash-account-text-limits.md) | Bank and cash account text limits | Product |
| [ACT-85](shared/actions/ACT-85-contact-name-and-external-id-lengths.md) | Contact name and external ID lengths | Product |
| [ACT-86](shared/actions/ACT-86-csv-import-file-size.md) | CSV import file size | Product |
| [ACT-87](shared/actions/ACT-87-contact-and-report-preview-sizes.md) | Contact and report preview sizes | Product |
| [ACT-88](shared/actions/ACT-88-registry-lookup-query-size.md) | Registry lookup query size | Product |
| [ACT-89](shared/actions/ACT-89-dashboard-list-and-layout-limits.md) | Dashboard list and layout limits | Product |
| [ACT-90](shared/actions/ACT-90-pipeline-and-stage-limits.md) | Pipeline and stage limits | Product |
| [ACT-91](shared/actions/ACT-91-deal-and-activity-text-limits.md) | Deal and activity text limits | Product |
| [ACT-92](shared/actions/ACT-92-document-list-filter-limits.md) | Document list filter limits | Product |
| [ACT-93](shared/actions/ACT-93-mail-settings-and-template-lengths.md) | Mail settings and template lengths | Product |
| [ACT-94](shared/actions/ACT-94-email-and-summary-lock-duration.md) | Email and summary lock duration | Product |
| [ACT-95](shared/actions/ACT-95-document-tag-limits.md) | Document tag limits | Product |
| [ACT-96](shared/actions/ACT-96-document-and-template-form-limits.md) | Document and template form limits | Product |
| [ACT-97](shared/actions/ACT-97-inbox-structured-reads-and-notes.md) | Inbox structured reads and notes | Product |
| [ACT-98](shared/actions/ACT-98-inventory-item-and-movement-form-limits.md) | Inventory item and movement form limits | Product |
| [ACT-99](shared/actions/ACT-99-notification-change-batch-size.md) | Notification change batch size | Product |
| [ACT-100](shared/actions/ACT-100-webhook-settings-and-delivery-history-limits.md) | Webhook settings and delivery history limits | Product |
| [BANK-01](shared/banking/BANK-01-opening-balance-precision.md) | Opening balance precision | Product |
| [BANK-02](shared/banking/BANK-02-bank-and-cash-balances.md) | Bank and cash balances | Product |
| [BANK-03](shared/banking/BANK-03-csv-amount-parsing.md) | CSV amount parsing | Product |
| [BANK-04](shared/banking/BANK-04-credit-and-debit-columns.md) | Credit and debit columns | Product |
| [BANK-05](shared/banking/BANK-05-gpc-amounts-and-dates.md) | GPC amounts and dates | Product |
| [BANK-06](shared/banking/BANK-06-statement-import-counts.md) | Statement identifiers, replay checks and import counts | Product |
| [BANK-07](shared/banking/BANK-07-account-matching-tolerance.md) | Account matching tolerance | Product |
| [BANK-08](shared/banking/BANK-08-unique-automatic-payment-pairing.md) | Unique payment references and ambiguous remittance text | Product |
| [BANK-09](shared/banking/BANK-09-account-usage-checks.md) | Account usage checks | Product |
| [BANK-10](shared/banking/BANK-10-bank-account-selection-by-currency.md) | Bank account selection by currency | Product |
| [CZ-01](countries/cz/vat/CZ-01-turnover-gauge-angle.md) | Turnover gauge angle | Product |
| [CZ-02](countries/cz/vat/CZ-02-vat-statement-quarter-grouping.md) | VAT statement quarter grouping | Product |
| [DATE-01](shared/schedules/DATE-01-document-due-dates.md) | Document due dates | Product |
| [DATE-02](shared/schedules/DATE-02-quote-expiration.md) | Quote expiration | Product |
| [DATE-03](shared/schedules/DATE-03-invoice-due-and-overdue-days.md) | Invoice due and overdue days | Product |
| [DATE-04](shared/schedules/DATE-04-monthly-recurrence-alignment.md) | Monthly recurrence alignment | Product |
| [DATE-05](shared/schedules/DATE-05-resuming-a-schedule.md) | Resuming a schedule | Product |
| [DATE-06](shared/schedules/DATE-06-overlapping-forecast-windows.md) | Overlapping forecast windows | Product |
| [DATE-07](shared/schedules/DATE-07-date-tokens-in-templates.md) | Date tokens in templates | Product |
| [DATE-08](shared/schedules/DATE-08-invoice-reminder-eligibility.md) | Invoice reminder eligibility and sent count | Product |
| [DATE-09](shared/schedules/DATE-09-repeat-reminder-spacing.md) | Repeat reminder spacing | Product |
| [DATE-10](shared/schedules/DATE-10-expense-reminder-date.md) | Expense reminder date | Product |
| [DATE-11](shared/schedules/DATE-11-list-period-boundaries.md) | List period boundaries | Product |
| [DATE-12](shared/schedules/DATE-12-export-period-boundaries.md) | Export period boundaries | Product |
| [DATE-13](shared/schedules/DATE-13-reminder-offset-and-clock-limits.md) | Reminder offset and clock limits | Product |
| [DATE-14](shared/schedules/DATE-14-recurrence-interval-and-payment-term-bounds.md) | Recurrence interval and payment term bounds | Product |
| [DATE-15](shared/schedules/DATE-15-recurring-expense-start-and-resume-checks.md) | Recurring expense start and resume checks | Product |
| [DATE-16](shared/schedules/DATE-16-mcp-invoice-resume-date-preview.md) | MCP invoice resume date preview | Product |
| [DOC-01](shared/documents/DOC-01-currency-precision-limits.md) | Currency precision limits | Product |
| [DOC-02](shared/documents/DOC-02-percentage-point-conversion.md) | Percentage point conversion | Product |
| [DOC-03](shared/documents/DOC-03-intermediate-decimal-arithmetic.md) | Intermediate decimal arithmetic | Product |
| [DOC-04](shared/documents/DOC-04-money-and-quantity-serialization.md) | Money and quantity serialization | Product |
| [DOC-05](shared/documents/DOC-05-proportional-allocation.md) | Proportional allocation | Product |
| [DOC-06](shared/documents/DOC-06-default-local-currency.md) | Default local currency | Product |
| [DOC-07](shared/documents/DOC-07-effective-vat-rates.md) | Effective VAT rates | Verified |
| [DOC-08](shared/documents/DOC-08-exchange-rate-lookup.md) | Exchange rate lookup by issuer | Verified |
| [DOC-09](shared/documents/DOC-09-document-exchange-rate.md) | Document exchange rates, date changes and proforma payments | Verified |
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
| [DOC-23](shared/payments/DOC-23-payment-split-across-vat-rates.md) | Payment split across VAT rates | Verified |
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
| [DOC-38](shared/documents/DOC-38-document-previews-and-import-comparison.md) | Document previews and import comparison | Product |
| [DOC-39](shared/documents/DOC-39-invoice-tab-counts-and-totals.md) | Invoice tab counts and totals | Product |
| [DOC-40](shared/documents/DOC-40-printed-balances.md) | Printed balances | Product |
| [DOC-41](shared/documents/DOC-41-printed-monetary-precision.md) | Printed monetary precision | Product |
| [DOC-42](shared/documents/DOC-42-payment-qr-amount.md) | Payment QR amount | Verified |
| [DOC-43](shared/documents/DOC-43-electronic-invoice-preparation.md) | Electronic invoice preparation and credit signs | Verified |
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
| [DOC-55](shared/payments/DOC-55-remaining-advance-by-vat-rate.md) | Remaining advance by VAT rate | Product |
| [DOC-56](shared/payments/DOC-56-historical-advance-quantity-split.md) | Historical advance quantity split | Product |
| [DOC-57](shared/payments/DOC-57-combined-settlement-line-summary.md) | Combined settlement line summary | Product |
| [MOD-01](shared/models/MOD-01-inventory-price-precision.md) | Inventory price precision | Product |
| [MOD-02](shared/models/MOD-02-inventory-movement-scale-and-direction.md) | Inventory movement scale and direction | Product |
| [MOD-03](shared/models/MOD-03-exchange-rate-storage.md) | Exchange rate storage | Product |
| [MOD-04](shared/models/MOD-04-vat-rate-representation.md) | VAT rate representation | Product |
| [MOD-05](countries/cz/banking/MOD-05-historical-czech-payment-references.md) | Historical Czech payment references | Product |
| [MOD-06](countries/cz/income-tax/MOD-06-tax-form-boundaries.md) | Tax form boundaries | Product |
| [MOD-07](countries/cz/eet/MOD-07-czech-tax-amount-storage.md) | Czech tax amount storage | Product |
| [MOD-08](shared/models/MOD-08-movement-direction-and-pairing.md) | Movement direction and pairing | Product |
| [MOD-09](shared/models/MOD-09-company-business-day.md) | Company business day | Product |
| [MOD-10](shared/models/MOD-10-report-query-period-bounds.md) | Report query period bounds | Product |
| [MOD-11](shared/models/MOD-11-quote-status-date.md) | Quote status date | Product |
| [MOD-12](shared/models/MOD-12-invoice-payment-and-due-flags.md) | Invoice payment and due flags | Product |
| [MOD-13](shared/models/MOD-13-invoice-tab-membership.md) | Invoice tab membership | Product |
| [MOD-14](shared/models/MOD-14-expense-overdue-state.md) | Expense overdue state | Product |
| [MOD-15](shared/models/MOD-15-expense-month-window.md) | Expense month window | Product |
| [MOD-16](shared/models/MOD-16-recurring-invoice-state.md) | Recurring invoice state | Product |
| [MOD-17](shared/models/MOD-17-change-window-bounds.md) | Change window bounds | Product |
| [MOD-18](shared/models/MOD-18-dashboard-cell-bounds.md) | Dashboard cell bounds | Product |
| [MOD-19](shared/models/MOD-19-plan-preview-defaults.md) | Plan preview defaults | Product |
| [MOD-20](shared/models/MOD-20-recent-bank-movements.md) | Recent bank movements | Product |
| [MOD-21](shared/models/MOD-21-email-sending-time-options.md) | Email sending time options | Product |
| [MOD-22](countries/cz/income-tax/MOD-22-czech-expense-percentage-choices.md) | Czech expense percentage choices | Verified |
| [NUM-01](shared/numbering/NUM-01-number-series-period.md) | Number series period | Product |
| [NUM-02](shared/numbering/NUM-02-next-available-document-number.md) | Next available document number | Product |
| [NUM-03](shared/numbering/NUM-03-automatic-payment-reference.md) | Automatic payment reference | Product |
| [OPS-01](shared/operations/OPS-01-list-page-sizes.md) | List page sizes | Product |
| [OPS-02](shared/operations/OPS-02-invoice-bundle-limits.md) | Invoice bundle limits | Product |
| [OPS-03](shared/operations/OPS-03-bank-statement-upload-limit.md) | Bank statement upload limit | Product |
| [OPS-04](shared/operations/OPS-04-inbox-upload-limits.md) | Inbox upload limits | Product |
| [OPS-05](shared/operations/OPS-05-request-rate-buckets.md) | Login and request rate limits | Product |
| [OPS-06](shared/operations/OPS-06-mcp-request-timing.md) | MCP request timing | Product |
| [OPS-07](shared/operations/OPS-07-mcp-grant-lifetimes.md) | MCP grant lifetimes | Product |
| [OPS-08](shared/operations/OPS-08-client-metadata-bounds.md) | Client metadata bounds | Product |
| [OPS-09](shared/operations/OPS-09-session-time-windows.md) | Sessions, password confirmation and login challenges | Product |
| [OPS-10](shared/operations/OPS-10-visit-result-retention.md) | Visit result retention | Product |
| [OPS-11](shared/operations/OPS-11-scheduler-intervals.md) | Scheduler intervals | Product |
| [OPS-12](shared/operations/OPS-12-daily-background-jobs.md) | Daily background jobs | Product |
| [OPS-13](shared/operations/OPS-13-scheduled-mail-batches.md) | Scheduled mail batches | Product |
| [OPS-14](shared/operations/OPS-14-export-job-retry-policy.md) | Export job retry policy | Product |
| [OPS-15](shared/operations/OPS-15-storage-deletion-recovery.md) | Storage deletion recovery | Product |
| [OPS-16](shared/operations/OPS-16-webhook-listener-timeout.md) | Webhook listener timeout | Product |
| [OPS-17](shared/operations/OPS-17-dashboard-goal-year.md) | Dashboard goal year | Product |
| [OPS-18](shared/operations/OPS-18-remote-storage-timeouts.md) | Remote storage timeouts | Product |
| [OPS-19](shared/operations/OPS-19-pdf-converter-timeout.md) | PDF converter timeout | Product |
| [OPS-20](shared/operations/OPS-20-registry-lookup-timeouts.md) | Registry lookup timeouts | Product |
| [OPS-21](countries/cz/currency/OPS-21-exchange-feed-timeout.md) | Exchange feed timeout | Product |
| [OPS-22](countries/cz/eet/OPS-22-certificate-request-timeout.md) | Certificate request timeout | Product |
| [OPS-23](countries/cz/eet/OPS-23-sale-delivery-job-timeout.md) | Sale delivery job timeout | Product |
| [OPS-24](shared/operations/OPS-24-branding-image-size-limit.md) | Branding image size limit | Product |
| [OPS-25](shared/operations/OPS-25-authenticator-time-window.md) | Authenticator time window and replay protection | Product |
| [OPS-26](shared/operations/OPS-26-recovery-code-inventory.md) | Single-use recovery codes | Product |
| [OPS-27](shared/operations/OPS-27-mcp-client-quota.md) | MCP client quota | Product |
| [OPS-28](shared/operations/OPS-28-mcp-client-metadata-field-limits.md) | MCP client metadata field limits | Product |
| [OPS-29](shared/operations/OPS-29-personal-event-page-size.md) | Personal event page size | Product |
| [OPS-30](shared/operations/OPS-30-account-and-profile-name-lengths.md) | Account and profile name lengths | Product |
| [OPS-31](shared/operations/OPS-31-new-password-length.md) | New password length | Product |
| [OPS-32](shared/operations/OPS-32-browser-currency-precision-map.md) | Browser currency precision map | Product |
| [OPS-33](shared/operations/OPS-33-mcp-expense-line-completeness.md) | MCP expense line completeness | Product |
| [OPS-34](shared/operations/OPS-34-contact-picker-result-count.md) | Contact picker result count | Product |
| [OPS-35](shared/operations/OPS-35-inventory-search-term-bounds.md) | Inventory search term bounds | Product |
| [OPS-36](shared/operations/OPS-36-session-list-page-size.md) | Session list page size | Product |
| [OPS-37](shared/operations/OPS-37-mcp-token-and-revocation-body-limits.md) | MCP token and revocation body limits | Product |
| [OPS-38](shared/operations/OPS-38-worksheet-title-length.md) | Worksheet title length | Product |
| [REP-01](shared/reports/REP-01-report-date-and-vat-basis.md) | Report date and VAT basis | Product |
| [REP-02](shared/reports/REP-02-invoiced-income.md) | Invoiced income | Product |
| [REP-03](shared/reports/REP-03-reportable-expenses.md) | Reportable expenses | Verified |
| [REP-04](shared/reports/REP-04-expenses-after-deductible-vat.md) | Expenses after deductible VAT | Verified |
| [REP-05](shared/reports/REP-05-cash-receipts-and-payments.md) | Cash receipts and payments | Verified |
| [REP-06](shared/reports/REP-06-vat-allocated-to-partial-payments.md) | VAT allocated to partial payments | Product |
| [REP-07](shared/reports/REP-07-linked-payment-tax-source.md) | Linked payment tax source | Verified |
| [REP-08](shared/reports/REP-08-paid-cost-after-partial-vat-deduction.md) | Paid cost after partial VAT deduction | Verified |
| [REP-09](shared/reports/REP-09-annual-report-windows.md) | Annual report windows | Product |
| [REP-10](shared/reports/REP-10-rounded-report-rows-and-totals.md) | Rounded report rows and totals | Product |
| [REP-11](shared/reports/REP-11-year-over-year-change.md) | Year-over-year change | Product |
| [REP-12](shared/reports/REP-12-five-year-period-detail.md) | Five-year period detail | Product |
| [REP-13](shared/reports/REP-13-primary-report-tag.md) | Primary report tag | Product |
| [REP-14](shared/reports/REP-14-positive-tag-shares.md) | Positive tag shares | Product |
| [REP-15](shared/reports/REP-15-tagged-document-totals.md) | Tagged document totals | Product |
| [REP-16](shared/reports/REP-16-suggested-monthly-plan.md) | Suggested monthly plan | Product |
| [REP-17](shared/reports/REP-17-planned-and-actual-profit.md) | Planned and actual profit | Product |
| [REP-18](shared/reports/REP-18-goal-difference-and-fulfilment.md) | Goal difference and fulfilment | Product |
| [REP-19](shared/reports/REP-19-mcp-report-totals.md) | MCP report totals | Product |
| [REP-20](countries/cz/vat/REP-20-annual-vat-turnover-source.md) | Annual VAT turnover source | Verified |
| [REP-21](countries/cz/vat/REP-21-turnover-after-reverse-charge.md) | Turnover after reverse charge | Verified |
| [REP-22](countries/cz/vat/REP-22-turnover-limit-progress.md) | Turnover limit progress | Verified |
| [REP-23](shared/reports/REP-23-dashboard-period-and-unpaid-values.md) | Dashboard period and unpaid values | Product |
| [REP-24](shared/reports/REP-24-unpaid-and-overdue-cards.md) | Unpaid and overdue cards | Product |
| [REP-25](shared/reports/REP-25-account-balance-and-freshness.md) | Account balance and freshness | Product |
| [REP-26](shared/reports/REP-26-thirty-day-cash-flow-forecast.md) | Thirty-day cash-flow forecast | Product |
| [REP-27](shared/reports/REP-27-scheduled-cash-flow-dates.md) | Scheduled cash-flow dates | Product |
| [REP-28](shared/reports/REP-28-recurring-plan-totals.md) | Recurring plan totals | Product |
| [REP-29](shared/reports/REP-29-contact-ranking-order.md) | Contact ranking order | Product |
| [REP-30](shared/reports/REP-30-customer-revenue-ranking.md) | Customer revenue ranking | Product |
| [REP-31](shared/reports/REP-31-net-debtor-ranking.md) | Net debtor ranking | Product |
| [REP-32](shared/reports/REP-32-supplier-and-creditor-rankings.md) | Supplier and creditor rankings | Product |
| [REP-33](shared/reports/REP-33-contact-revenue-and-spending-history.md) | Contact revenue and spending history | Product |
| [REP-34](shared/reports/REP-34-average-payment-delay.md) | Average payment delay | Product |
| [REP-35](shared/reports/REP-35-contacts-overdue-for-a-new-invoice.md) | Contacts overdue for a new invoice | Product |
| [REP-36](shared/reports/REP-36-contact-section-totals.md) | Contact section totals | Product |
| [REP-37](shared/reports/REP-37-invoice-tab-counters.md) | Invoice tab counters | Product |
| [REP-38](shared/reports/REP-38-estimate-and-expense-tabs.md) | Estimate and expense tabs | Product |
| [REP-39](shared/reports/REP-39-bulk-selection-total.md) | Bulk selection total | Product |
| [REP-40](shared/reports/REP-40-deal-currency-conversion.md) | Deal currency conversion | Product |
| [REP-41](shared/reports/REP-41-pipeline-stage-value.md) | Pipeline stage value | Product |
| [REP-42](shared/inventory/REP-42-stock-level-and-recent-movement.md) | Stock level and recent movement | Product |
| [REP-43](shared/inventory/REP-43-negative-stock-guard.md) | Negative stock guard | Product |
| [REP-44](shared/inventory/REP-44-dated-stocktake-and-import-adjustments.md) | Dated stocktake and import adjustments | Product |
| [REP-45](shared/inventory/REP-45-manual-inventory-movement.md) | Manual inventory movement | Product |
| [REP-46](shared/inventory/REP-46-stock-changes-from-documents.md) | Stock changes from documents | Product |
| [REP-47](shared/inventory/REP-47-moving-average-acquisition-cost.md) | Moving average acquisition cost | Verified |
| [REP-48](shared/inventory/REP-48-stock-valuation-after-issues.md) | Stock valuation after issues | Verified |
| [REP-49](shared/inventory/REP-49-unit-margin-and-percentage.md) | Unit margin and percentage | Product |
| [REP-50](shared/inventory/REP-50-monthly-movement-margin.md) | Monthly movement margin | Product |
| [REP-51](shared/inventory/REP-51-opening-stock-movement.md) | Opening stock movement | Product |
| [REP-52](shared/inventory/REP-52-inventory-cleanup-counts.md) | Inventory cleanup counts | Product |
| [REP-53](shared/inventory/REP-53-stock-decreases-after-document-edits.md) | Stock decreases after document edits | Product |
| [REP-54](shared/inventory/REP-54-movement-quantity-and-batch-bounds.md) | Movement quantity and batch bounds | Product |
| [REP-55](shared/inventory/REP-55-mcp-stock-movement-precision.md) | MCP stock movement precision | Product |
| [REP-56](shared/inventory/REP-56-inventory-suggestion-prices-by-document-and-currency.md) | Inventory suggestion prices by document and currency | Product |
| [REP-57](shared/inventory/REP-57-catalogue-unit-price-precision-and-foreign-entries.md) | Catalogue unit price precision and foreign entries | Product |
| [REP-58](shared/inventory/REP-58-inventory-csv-and-dated-stocktake-quantities.md) | Inventory CSV and dated stocktake quantities | Product |
| [REP-59](shared/inventory/REP-59-imported-stock-creation-and-blank-price-cells.md) | Imported stock creation and blank price cells | Product |
| [REP-60](shared/inventory/REP-60-stock-movement-edit-and-copy-defaults.md) | Stock movement edit and copy defaults | Product |
| [REP-61](shared/inventory/REP-61-monthly-stock-movement-grouping.md) | Monthly stock movement grouping | Product |
| [REP-62](shared/reports/REP-62-monthly-goal-storage-and-precision.md) | Monthly goal storage and precision | Product |
| [REP-63](shared/reports/REP-63-mcp-report-period-validation.md) | MCP report period validation | Product |
| [REP-64](shared/reports/REP-64-unpaid-invoice-net-amount.md) | Unpaid invoice net amount | Product |
| [REP-65](shared/reports/REP-65-dashboard-period-keys.md) | Dashboard period keys | Product |
| [REP-66](shared/reports/REP-66-cash-flow-forecast-intervals.md) | Cash flow forecast intervals | Product |
| [REP-67](shared/reports/REP-67-current-report-period-number.md) | Current report period number | Product |
| [SQL-101](shared/reports/SQL-101-contact-estimate-counts.md) | Contact estimate counts and preview limits | Product |
| [SQL-102](shared/reports/SQL-102-ledger-calendar-grouping.md) | Ledger grouping by calendar date | Product |
| [SQL-103](shared/schedules/SQL-103-overdue-reminder-history.md) | Overdue reminder history | Product |
| [SQL-104](shared/reports/SQL-104-paid-business-cost.md) | Paid business cost | Product |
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
| [SUP-13](shared/services/SUP-13-statement-column-detection.md) | Statement column detection | Product |
| [SUP-14](shared/services/SUP-14-statement-number-normalization.md) | Statement number normalization | Product |
| [SUP-15](shared/services/SUP-15-statement-date-and-row-handling.md) | Statement date and row handling | Product |
| [SUP-16](shared/services/SUP-16-csv-movement-identity.md) | CSV movement identity | Product |
| [SUP-17](shared/services/SUP-17-gpc-movement-identity-and-account.md) | GPC movement identity and account | Product |
| [SUP-18](shared/services/SUP-18-spreadsheet-row-mapping.md) | Spreadsheet row mapping | Product |
| [SUP-19](shared/services/SUP-19-spreadsheet-numeric-styles.md) | Spreadsheet numeric styles | Product |
| [SUP-20](shared/services/SUP-20-spreadsheet-cell-coordinates.md) | Spreadsheet cell coordinates | Product |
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
| [SUP-52](shared/services/SUP-52-report-query-windows.md) | Report query windows | Product |
| [SUP-53](shared/services/SUP-53-adjacent-payment-aggregation.md) | Adjacent payment aggregation | Product |
| [SUP-54](shared/services/SUP-54-tag-and-document-order.md) | Tag and document order | Product |
| [SUP-55](shared/services/SUP-55-ranking-ties-and-limits.md) | Ranking ties and limits | Product |
| [SUP-56](shared/services/SUP-56-missing-versus-zero-plan-adjustment.md) | Missing versus zero plan adjustment | Product |
| [SUP-57](shared/services/SUP-57-cash-flow-interval-rounding.md) | Cash flow interval rounding | Product |
| [SUP-58](shared/services/SUP-58-inventory-period-filters.md) | Inventory period filters | Product |
| [SUP-59](shared/services/SUP-59-recurring-report-keys-and-counts.md) | Recurring report keys and counts | Product |
| [SUP-60](shared/services/SUP-60-rss-character-ranges.md) | RSS character ranges | Verified |
| [SUP-61](shared/services/SUP-61-qr-module-runs.md) | Payment QR module runs | Product |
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
| [TAX-53](countries/cz/eet/TAX-53-eet-renewal-window.md) | EET renewal window and polling | Verified |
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
| [TAX-73](countries/cz/vat/TAX-73-control-statement-row-numbering.md) | Control statement row numbering | Verified |
| [TAX-74](countries/cz/vat/TAX-74-control-statement-aggregate-amount-width.md) | Control statement aggregate amount width | Verified |
| [TAX-75](countries/cz/vat/TAX-75-recapitulative-statement-row-numbering.md) | Recapitulative statement row numbering | Verified |
| [TAX-76](countries/cz/vat/TAX-76-annual-vat-settlement.md) | Annual VAT deduction settlement | Verified |
| [UI-01](shared/display/UI-01-money-precision.md) | Money precision | Product |
| [UI-02](shared/display/UI-02-goal-percentage-input.md) | Goal percentage input | Product |
| [UI-03](shared/display/UI-03-category-sector-angles.md) | Category sector angles | Product |
| [UI-04](shared/display/UI-04-readable-axis-steps.md) | Readable axis steps | Product |
| [UI-05](shared/display/UI-05-monthly-api-usage.md) | Monthly API usage | Product |
| [UI-06](shared/display/UI-06-company-record-counts.md) | Company record counts | Product |
| [UI-07](shared/display/UI-07-background-process-health.md) | Background process health | Product |
| [UI-201](shared/browser/UI-201-printed-vat-currency-columns.md) | Printed VAT currency columns | Product |
| [UI-202](shared/browser/UI-202-printed-settlement-vat-table.md) | Printed settlement VAT table | Product |
| [UI-203](shared/browser/UI-203-goal-editor-month-matching.md) | Goal editor month matching | Product |
| [UI-204](shared/browser/UI-204-keyboard-shortcut-sequence-timeout.md) | Keyboard shortcut sequence timeout | Product |
| [UI-205](shared/browser/UI-205-bank-account-icon-palette.md) | Bank account icon palette | Product |
| [UI-206](shared/browser/UI-206-printed-bank-identifier-selection.md) | Printed bank identifier selection | Product |
| [UI-207](shared/browser/UI-207-printed-document-date-selection.md) | Printed document date selection | Product |
| [UI-208](shared/browser/UI-208-payment-dialog-balance-visibility.md) | Payment dialog balance visibility | Product |
| [UI-209](shared/browser/UI-209-invoice-rate-emptiness.md) | Invoice rate emptiness | Product |
| [UI-210](shared/browser/UI-210-contact-payment-delay-label.md) | Contact payment delay label | Product |
| [UI-211](shared/browser/UI-211-invoice-due-countdown.md) | Invoice due countdown | Product |
| [UI-212](shared/browser/UI-212-dashboard-bucket-navigation.md) | Dashboard bucket navigation | Product |
| [WEB-01](shared/browser/WEB-01-decimal-entry.md) | Decimal entry | Product |
| [WEB-02](shared/browser/WEB-02-payment-amount-equality.md) | Payment amount equality | Product |
| [WEB-03](shared/browser/WEB-03-payment-request-fields.md) | Payment request fields | Product |
| [WEB-04](shared/browser/WEB-04-expense-payment-quote.md) | Expense payment quote | Product |
| [WEB-05](shared/browser/WEB-05-number-and-currency-display.md) | Number and currency display | Product |
| [WEB-06](shared/browser/WEB-06-invalid-line-editors.md) | Invalid line editors | Product |
| [WEB-07](shared/browser/WEB-07-document-line-editing.md) | Document line editing | Product |
| [WEB-08](shared/browser/WEB-08-vat-option-matching.md) | VAT option matching | Product |
| [WEB-09](shared/browser/WEB-09-rate-precision-by-view.md) | Rate precision by view | Product |
| [WEB-10](shared/browser/WEB-10-deal-amount-and-rate.md) | Deal amount and rate | Product |
| [WEB-11](shared/browser/WEB-11-inventory-quantity-checks.md) | Inventory quantity checks | Product |
| [WEB-12](shared/browser/WEB-12-movement-price-selection.md) | Movement price selection | Product |
| [WEB-13](shared/browser/WEB-13-stock-fields-and-display.md) | Stock fields and display | Product |
| [WEB-14](shared/browser/WEB-14-invoice-line-detail.md) | Invoice line detail | Product |
| [WEB-15](shared/browser/WEB-15-tax-and-rounding-visibility.md) | Tax and rounding visibility | Product |
| [WEB-16](shared/browser/WEB-16-remaining-payment-actions.md) | Remaining payment actions | Product |
| [WEB-17](shared/browser/WEB-17-expense-option-count.md) | Expense option count | Product |
| [WEB-18](shared/browser/WEB-18-calendar-date-input.md) | Calendar date input | Product |
| [WEB-19](shared/browser/WEB-19-date-only-formatting.md) | Date-only formatting | Product |
| [WEB-20](shared/browser/WEB-20-account-local-event-time.md) | Account-local event time | Product |
| [WEB-21](shared/browser/WEB-21-report-period-navigation.md) | Report period navigation | Product |
| [WEB-22](shared/browser/WEB-22-year-steps-and-row-numbers.md) | Year steps and row numbers | Product |
| [WEB-23](shared/browser/WEB-23-month-and-quarter-choices.md) | Month and quarter choices | Product |
| [WEB-24](shared/browser/WEB-24-payment-term-controls.md) | Payment term controls | Product |
| [WEB-25](shared/browser/WEB-25-recurring-schedule-inputs.md) | Recurring schedule inputs | Product |
| [WEB-26](shared/browser/WEB-26-reminder-and-sending-controls.md) | Reminder and sending controls | Product |
| [WEB-27](countries/cz/income-tax/WEB-27-advance-payment-prefill.md) | Advance payment prefill | Verified |
| [WEB-28](countries/cz/income-tax/WEB-28-deduction-input-limits.md) | Deduction input limits | Product |
| [WEB-29](countries/cz/vat/WEB-29-turnover-threshold-controls.md) | Turnover threshold controls | Verified |
| [WEB-30](shared/browser/WEB-30-number-series-builder.md) | Number series builder | Product |
| [WEB-31](shared/browser/WEB-31-income-axis-bounds.md) | Income axis bounds | Product |
| [WEB-32](shared/browser/WEB-32-income-bar-dimensions.md) | Income bar dimensions | Product |
| [WEB-33](shared/browser/WEB-33-narrow-chart-labels.md) | Narrow chart labels | Product |
| [WEB-34](shared/browser/WEB-34-plan-chart-scaling.md) | Plan chart scaling | Product |
| [WEB-35](shared/browser/WEB-35-pie-sectors-and-highlight.md) | Pie sectors and highlight | Product |
| [WEB-36](shared/browser/WEB-36-report-change-indicators.md) | Report change indicators | Product |
| [WEB-37](shared/browser/WEB-37-dashboard-zero-states.md) | Dashboard zero states | Product |
| [WEB-38](shared/browser/WEB-38-widget-size-selection.md) | Widget size selection | Product |
| [WEB-39](shared/browser/WEB-39-two-column-widget-placement.md) | Two-column widget placement | Product |
| [WEB-40](shared/browser/WEB-40-mobile-dashboard-flow.md) | Mobile dashboard flow | Product |
| [WEB-41](shared/browser/WEB-41-dashboard-widget-availability.md) | Dashboard widget availability | Product |
| [WEB-42](shared/browser/WEB-42-shortcut-ordering-and-limits.md) | Shortcut ordering and limits | Product |
| [WEB-43](shared/browser/WEB-43-balance-and-draft-summaries.md) | Balance and draft summaries | Product |
| [WEB-44](shared/browser/WEB-44-selection-totals.md) | Selection totals | Product |
| [WEB-45](shared/browser/WEB-45-filter-summaries.md) | Filter summaries | Product |
| [WEB-46](shared/browser/WEB-46-pagination-controls.md) | Pagination controls | Product |
| [WEB-47](shared/browser/WEB-47-settings-list-paging.md) | Settings list paging | Product |
| [WEB-48](shared/browser/WEB-48-unsaved-navigation-reversal.md) | Unsaved navigation reversal | Product |
| [WEB-49](shared/browser/WEB-49-changed-settings-payload.md) | Changed settings payload | Product |
| [WEB-50](shared/browser/WEB-50-settings-search-normalization.md) | Settings search normalization | Product |
| [WEB-51](shared/browser/WEB-51-lookup-thresholds-and-delays.md) | Lookup thresholds and delays | Product |
| [WEB-52](shared/browser/WEB-52-preview-and-autosave-delays.md) | Preview and autosave delays | Product |
| [WEB-53](shared/browser/WEB-53-client-countdowns.md) | Client countdowns | Product |
| [WEB-54](shared/browser/WEB-54-file-size-formatting.md) | File size formatting | Product |
| [WEB-55](shared/browser/WEB-55-attachment-batch-limits.md) | Attachment batch limits | Product |
| [WEB-56](shared/browser/WEB-56-inbox-upload-capacity.md) | Inbox upload capacity | Product |
| [WEB-57](shared/browser/WEB-57-import-preview-limits.md) | Import preview limits | Product |
| [WEB-58](shared/browser/WEB-58-account-identifiers.md) | Account identifiers | Product |
| [WEB-59](shared/browser/WEB-59-schedule-groups.md) | Schedule groups | Product |
| [WEB-60](shared/browser/WEB-60-deal-stage-progress.md) | Deal stage progress | Product |
| [WEB-61](shared/browser/WEB-61-deal-board-movement.md) | Deal board movement | Product |
| [WEB-62](shared/browser/WEB-62-webhook-event-selection.md) | Webhook event selection | Product |
| [WEB-63](shared/browser/WEB-63-consent-permission-totals.md) | Consent permission totals | Product |
| [WEB-64](shared/browser/WEB-64-connected-companies.md) | Connected companies | Product |
| [WEB-65](shared/browser/WEB-65-password-character-count.md) | Password character count | Product |
| [WEB-66](shared/browser/WEB-66-port-and-code-constraints.md) | Port and code constraints | Product |
| [WEB-67](shared/browser/WEB-67-name-and-color-limits.md) | Name and color limits | Product |
| [WEB-68](shared/browser/WEB-68-template-token-insertion.md) | Template token insertion | Product |
| [WEB-69](shared/browser/WEB-69-text-color-on-custom-backgrounds.md) | Text color on custom backgrounds | Product |
| [WEB-70](shared/browser/WEB-70-tag-entry-deduplication.md) | Tag entry deduplication | Product |
| [WEB-71](shared/browser/WEB-71-contact-initials-and-colors.md) | Contact initials and colors | Product |
| [WEB-72](shared/browser/WEB-72-validation-message-grouping.md) | Validation message grouping | Product |
| [WEB-73](shared/browser/WEB-73-navigation-indicators.md) | Navigation indicators | Product |
| [WEB-74](shared/browser/WEB-74-postal-codes-and-flags.md) | Postal codes and flags | Product |
| [WEB-75](shared/browser/WEB-75-document-preview-scale.md) | Document preview scale | Product |
| [WEB-76](shared/browser/WEB-76-printed-title-thresholds.md) | Printed title thresholds | Product |
| [WEB-77](shared/browser/WEB-77-noir-heading-and-spacing.md) | Noir heading and spacing | Product |
| [WEB-78](shared/browser/WEB-78-digest-section-counts.md) | Digest section counts | Product |
| [WEB-79](shared/browser/WEB-79-localized-landing-examples.md) | Localized landing examples | Product |
| [WEB-80](shared/browser/WEB-80-receipt-animation-timing.md) | Receipt animation timing | Product |
| [WEB-81](shared/browser/WEB-81-ribbon-spacing-and-motion.md) | Ribbon spacing and motion | Product |
| [WEB-82](shared/browser/WEB-82-wordmark-clipping-and-pause.md) | Wordmark clipping and pause | Product |
| [WEB-83](shared/browser/WEB-83-client-identifiers-and-qr-freshness.md) | Client identifiers and QR freshness | Product |
| [WEB-84](shared/browser/WEB-84-automatic-rate-date.md) | Automatic rate date | Product |
| [WEB-85](shared/browser/WEB-85-signed-movement-styling.md) | Signed movement styling | Product |
| [WEB-86](shared/browser/WEB-86-additional-records-and-billing-warnings.md) | Additional records and billing warnings | Product |
| [WEB-87](shared/browser/WEB-87-advance-labels-and-settlement-data.md) | Advance labels and settlement data | Product |
| [WEB-88](shared/browser/WEB-88-menu-request-ordering.md) | Menu request ordering | Product |
| [WEB-89](shared/browser/WEB-89-dashboard-editor-slot-numbering-and-limits.md) | Dashboard editor slot numbering and limits | Product |
| [WEB-90](shared/browser/WEB-90-dashboard-layout-equivalence.md) | Dashboard layout equivalence | Product |
| [WEB-91](shared/browser/WEB-91-foreign-price-fallback-in-the-inventory-picker.md) | Foreign price fallback in the inventory picker | Product |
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
| [DE-32](countries/de/einvoicing/DE-32-ozg-re-email.md) | OZG-RE email submission and unconfirmed delivery | Product |
| [DE-37](countries/de/vat/DE-37-small-business-turnover-thresholds.md) | Small business thresholds, same-day refunds and crossing invoice | Verified |
| [DE-38](countries/de/vat/DE-38-qualifying-receipts.md) | Qualifying receipts and saved exclusions | Partial |
| [DE-39](countries/de/vat/DE-39-vat-recognition-dates.md) | VAT recognition dates, published payment quotes, linked advances and refunds, including monthly receipt rounding, foreign balances and zero-gross corrections | Partial |
| [DE-33](countries/de/vat/DE-33-advance-vat-return.md) | Advance VAT return and prepaid supplies | Partial |
| [DE-34](countries/de/vat/DE-34-input-vat-and-eu-purchases.md) | Input VAT, saved deductions, EU self-assessment and foreign service advances | Partial |
| [DE-35](countries/de/vat/DE-35-recapitulative-statement.md) | Recapitulative statement and prepaid services | Partial |
| [DE-36](countries/de/vat/DE-36-monthly-quote-publications.md) | Monthly quote publications and scheduled import | Product |
| [DE-40](countries/de/banking/DE-40-payment-reference.md) | Electronic reference validation and legacy CSV overlap | Product |
| [DE-41](countries/de/banking/DE-41-bank-directory.md) | German IBAN bank lookup and directory updates | Product |
| [DE-42](countries/de/banking/DE-42-camt-053.md) | CAMT.053 bookings, batches and reversals | Product |
| [DE-43](countries/de/banking/DE-43-mt940.md) | MT940 balances, bank IDs and reversals | Product |
| [DE-44](countries/de/banking/DE-44-ecb-payment-rate.md) | ECB payment reference rate | Product |
| [DE-50](countries/de/accounting/DE-50-datev-postings.md) | DATEV monthly postings, § 19 accounts and exclusion review, correction snapshot, per-band tax keys and precision | Partial |
| [DE-51](countries/de/accounting/DE-51-eur-cash-timing.md) | EÜR cash timing and overpayment review | Partial |
| [DE-52](countries/de/accounting/DE-52-eur-fields.md) | EÜR receipt fields by VAT rate, § 19 exclusion review and input VAT | Partial |
| [DE-53](countries/de/accounting/DE-53-domestic-input-review.md) | Domestic input VAT review by purchase band | Product |
