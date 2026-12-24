# Additional calculations in application actions

[Register](README.md) · [Documents](documents.md) · [Reports](reports.md) · [Operations](operations.md)

These rules cover derived values in the Go actions, including database queries, thresholds and time windows. Unless stated otherwise, counts are per company and “today” uses the company time zone. Product behavior is described by source inspection. Links to tests identify related scenarios, without implying that every boundary was exercised.

## Counts, lists and selections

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

Examples cover [billing changes](../../tests/feature/billing_propagation_test.go), [contact merges](../../tests/feature/contact_merges_test.go), [invoice facets](../../tests/feature/invoice_facets_test.go) and [tag usage](../../tests/feature/tags_test.go).

## Payment effects and document settings

| ID | Calculation | Status |
|---|---|---|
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

Examples cover [matching](../../tests/feature/bank_pairing_test.go), [ledger accounts](../../tests/feature/bank_test.go) and [deduction settings](../../tests/feature/taxes_test.go).

## Recurrence and reminders

| ID | Calculation | Status |
|---|---|---|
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

**Dates and rates for ACT-29.** [Recurring invoices](../../actions/generators.go#L450) use occurrence day for the taxable date unless configured to use the previous month’s last day. [Recurring expenses](../../actions/expense_generators.go#L351) use occurrence day for both receipt and tax. An occurrence on the [company-local creation day](../../actions/recurring.go#L23) keeps the saved rate. Other occurrences [look up the taxable date](../../actions/generators.go#L439) under DOC-08. If there is no quote, the helper falls back to the saved rate only when daily rates are unsupported. Provider errors propagate.

Examples cover [schedule edits](../../tests/feature/schedule_edits_test.go), [recurring currency conversion](../../tests/feature/recurring_exchange_rates_test.go), [tasks](../../tests/feature/todos_test.go) and [notification delivery](../../tests/feature/notifications_test.go).

## Exports, imports and files

| ID | Calculation | Status |
|---|---|---|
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

Examples cover [selection](../../tests/feature/export_selection_test.go), [export formats](../../tests/feature/exports_test.go), [inbox limits](../../tests/feature/inbox_limits_test.go), [files](../../tests/feature/files_test.go) and [drafts](../../tests/feature/drafts_test.go).

## Delivery, cleanup and access windows

| ID | Calculation | Status |
|---|---|---|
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

Examples cover [webhook delivery](../../tests/feature/webhooks_test.go), [mail retries](../../tests/feature/email_retries_test.go), [export queue](../../tests/feature/export_queue_test.go) and [MCP file limits](../../tests/feature/mcp_files_test.go).

## Additional rules from the coverage review

| ID | Calculation | Status |
|---|---|---|
| [ACT-66](shared/actions/ACT-66-mcp-deal-amount-and-rate-precision.md) | MCP deal amount and rate precision | Product |
| [ACT-67](shared/actions/ACT-67-mcp-payment-preview-amount-selection.md) | MCP payment preview amount selection | Product |
| [ACT-68](shared/actions/ACT-68-mcp-delivery-timing-preview.md) | MCP delivery timing preview | Product |
| [ACT-69](shared/actions/ACT-69-new-expense-date-and-quantity-defaults.md) | New expense date and quantity defaults | Product |
| [ACT-70](shared/actions/ACT-70-contact-payment-term-limits.md) | Contact payment term limits | Product |
| [ACT-71](shared/actions/ACT-71-inventory-movement-calendar-filters.md) | Inventory movement calendar filters | Product |
| [ACT-72](shared/actions/ACT-72-public-invoice-history-size.md) | Public invoice history size | Product |

## Search and document inputs

| ID | Calculation | Status |
|---|---|---|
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

## Expression review, 24 December 2026

| ID | Calculation | Status |
|---|---|---|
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
