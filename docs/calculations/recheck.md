# File-by-file calculation review

> **Historical snapshot.** The narrative predates the [scenario corrections](reviews.md#scenario-corrections). Status columns reflect the latest review. Use the [current register](README.md#all-rules) for the latest status of each rule.

[Register](README.md) · [Czechia](cz.md) · [Earlier findings](audit.md)

On 23 December 2026 three reviewers checked disjoint sets of pages against revision `c569ad6`. The review covered the formula, worked example, exceptions, source references and scope of the linked tests. Each row gives one concrete observation. Follow the ID for implementation links, legal sources and test limitations.

Of the original 488 pages, **408** were confirmed as written and **80** were updated. Updates include corrected formulas, examples, links and narrower descriptions of test coverage. **Three** pages were added and reviewed. Every ID appears once.

These results describe documentation accuracy. A confirmed page can describe a known legal discrepancy. The [legal statuses](README.md#reading-the-evidence) stayed unchanged for the original pages. The new rules are product choices.

## Coverage checks

The [source inventory](README.md#source-coverage) covered 1,207 files. Rechecking exclusions moved eight files into direct coverage. The new rules cover [contact terms](shared/actions/ACT-70-contact-payment-term-limits.md), [stock movement dates](shared/actions/ACT-71-inventory-movement-calendar-filters.md) and [public invoice history](shared/actions/ACT-72-public-invoice-history-size.md). Existing rules now cover public request limits, the registry query byte limit and bank lookup delays. Static inspection can miss branches inside files already linked to another calculation.

All 67 distinct external destinations responded after replacing the VAT filing instructions and three ČSSZ addresses. The check included HTML section anchors. Availability alone cannot establish that the cited text governs every case. The review did not independently rederive every legal conclusion for every historical period.

The support suite passed in 31 packages with caching disabled. Feature and browser test references were inspected. Those suites and live filing endpoints were outside this run.

## Results by ID

[ACT](#act) · [BANK](#bank) · [CZ](#cz) · [DATE](#date) · [DOC](#doc) · [MOD](#mod) · [NUM](#num) · [OPS](#ops) · [REP](#rep) · [SUP](#sup) · [TAX](#tax) · [UI](#ui) · [WEB](#web)

## ACT

| Rule | Page | Checked | Observation |
|---|---|---|---|
| [ACT-01](shared/actions/ACT-01-billing-update-preview.md) | Confirmed | BillingPropagationCountsOf | Locked matches stay in the total. SQL NULL mode satisfies neither comparison. |
| [ACT-02](shared/actions/ACT-02-applied-billing-updates.md) | Confirmed | PropagateBillingDetails | Both update statements contribute affected rows. A zero sum exits before logging. |
| [ACT-03](shared/actions/ACT-03-contact-merge-impact.md) | Confirmed | withContactCounts | The two deleted_at checks exclude trashed documents while the generator count lacks an activity condition. |
| [ACT-04](shared/actions/ACT-04-document-facet-counts.md) | Confirmed | All | The currency bucket drops its own predicate while preserving search and the other facet predicates. |
| [ACT-05](shared/actions/ACT-05-document-tag-counts.md) | Confirmed | All | The tag join counts links by tag ID, so one document can increment two groups. |
| [ACT-06](shared/actions/ACT-06-contact-filter-ranking.md) | Confirmed | Contacts | The 100-item pager measures overflow before missing selected contacts are appended at zero. |
| [ACT-07](shared/actions/ACT-07-payment-filter-boundaries.md) | Confirmed | invoiceListFilters | The lower branch excludes zero paid and both comparisons use total less advances. |
| [ACT-08](shared/actions/ACT-08-status-filter-cutoffs.md) | Confirmed | invoiceStatusesWhere | A due date equal to today remains current. The expense branch additionally permits null due dates. |
| [ACT-09](shared/actions/ACT-09-tag-usage-by-document-type.md) | Confirmed | TagUsagesOf | Two subqueries count tag links directly, without filtering cancelled documents. |
| [ACT-10](shared/actions/ACT-10-next-tag-color.md) | Confirmed | nextTagColor | The zero-based index is the company tag count modulo the length of TagColors. |
| [ACT-11](shared/actions/ACT-11-pipeline-utilization.md) | Confirmed | DealFlowPrefillOf | Count plus one suggests pipeline 4 after three. The stage query independently checks referenced IDs. |
| [ACT-12](shared/actions/ACT-12-contact-preview-limits.md) | Updated | EventsOf | Six contact events fit before overflow, while the separate feed and document limits are 15 and 50. |
| [ACT-13](shared/actions/ACT-13-quick-search-limits.md) | Updated | QuickSearch | Trimming precedes the two-rune gate and each permitted list uses a five-result limit. |
| [ACT-14](shared/actions/ACT-14-bulk-selection-cardinality.md) | Confirmed | distinctIDs | The 500-element request limit runs before first-seen deduplication. |
| [ACT-15](shared/actions/ACT-15-bulk-tag-replacement.md) | Confirmed | mergeTags | Removal precedes the EqualFold addition check, letting a removed name return once. |
| [ACT-16](shared/actions/ACT-16-expense-cash-voucher.md) | Confirmed | ExpenseCashVoucher | The renderer passes the entire expense total to both amount fields even when cash paid is lower. |
| [ACT-17](shared/actions/ACT-17-invoice-cash-receipt.md) | Updated | InvoiceCashReceipt | The stored positive paid amount wins, while the loop selects the maximum payment date. |
| [ACT-18](shared/actions/ACT-18-bulk-payment-date.md) | Confirmed | bulkPaidOn | A requested available due date wins over PaidOn and the company calendar fallback. |
| [ACT-19](shared/actions/ACT-19-ledger-movement-amount.md) | Confirmed | paymentMovement | The insert uses coalesce(account_amount, amount) with the expense sign reversed. Existing movements take another branch. |
| [ACT-20](shared/actions/ACT-20-ledger-deletion-eligibility.md) | Confirmed | withLedgerUsage | A single invoice reference prevents deletion even if the movement count is zero. |
| [ACT-21](shared/actions/ACT-21-statement-preview-and-candidate-order.md) | Confirmed | PairingCandidates | A reference match precedes absolute distance, null-last due date and ID. Candidate and preview limits differ. |
| [ACT-22](shared/actions/ACT-22-invoice-settlement-after-edits.md) | Confirmed | updateInvoice | A raised payable reopens an uncovered paid invoice. The recalculation preserves cancellation. |
| [ACT-23](shared/actions/ACT-23-expense-settlement-after-edits.md) | Confirmed | updateExpense | The completion branch requires a changed total and positive coverage, unlike the currency guard against any nonzero payment. |
| [ACT-24](shared/actions/ACT-24-default-vat-selection.md) | Confirmed | defaultVatRate | The first country rate wins. With none, the settings fallback checks the range and fractional precision. |
| [ACT-25](countries/cz/income-tax/ACT-25-spouse-deduction-months.md) | Confirmed | TaxDeductionsForm.Rules | The code subtracts the clamped ordinary count from twelve. Nine leaves a maximum of three doubled months. |
| [ACT-26](shared/actions/ACT-26-recurring-expense-payment-term.md) | Confirmed | ExpenseGeneratorPrefillOf | DaysUntil floors a negative payment term at zero. A missing due date leaves defaults intact. |
| [ACT-27](shared/actions/ACT-27-rescheduled-expense-index.md) | Confirmed | expenseStartIndex | Only a positive occurrence count and coincident old last and new first dates advance the index to one. |
| [ACT-28](shared/actions/ACT-28-invoice-schedule-realignment.md) | Updated | scheduleGenerator | The restart branch rejects past starts and a resumed inactive schedule also passes through generatorResumeOn. |
| [ACT-29](shared/actions/ACT-29-due-work-across-time-zones.md) | Confirmed | runDueGenerators | The coarse UTC query reaches tomorrow. Individual generators stop at the local or supplied date. |
| [ACT-30](shared/actions/ACT-30-recurring-invoice-forecast.md) | Updated | RecurringInvoiceStatsOf | The active count is assigned before skipping missing next dates. Only dated plans carry gross and net. |
| [ACT-31](shared/actions/ACT-31-recurring-expense-forecast.md) | Confirmed | RecurringExpenseStatsOf | Each plan takes net VAT-row bases. Dates start from NextOccurrenceOn even if it is behind today. |
| [ACT-32](shared/actions/ACT-32-deal-reminder-cutoff.md) | Confirmed | ScanTodos | The SQL reminder uses an open deal, a null completion date and a due date strictly before today. |
| [ACT-33](shared/actions/ACT-33-task-and-movement-badges.md) | Confirmed | TodoSummaryOf | The filtered count includes only positive movements. Subtracting it leaves zero in the outgoing bucket. |
| [ACT-34](countries/cz/eet/ACT-34-eet-waiting-tasks.md) | Confirmed | ScanTodos | The EET status filter and strict sold_at comparison exclude a sale exactly 24 hours old. |
| [ACT-35](shared/actions/ACT-35-digest-eligibility.md) | Confirmed | SendNotificationDigests | The local-hour guard applies only to clock-based runs. An empty digest completes its day without a send. |
| [ACT-36](shared/actions/ACT-36-daily-digest-window.md) | Confirmed | digestSections | The two adjacent local midnights bound yesterday. Today’s open steps use a separate query. |
| [ACT-37](shared/actions/ACT-37-monthly-summary-eligibility.md) | Confirmed | SendMonthlySummaries | Tomorrow in UTC widens candidate selection before each report-visible company’s calendar is checked. |
| [ACT-38](shared/actions/ACT-38-monthly-summary-amounts.md) | Confirmed | sendMonthlySummary | Previous-month data uses ReportIssued and ReportWithoutVat. Each company supplies its own currency. |
| [ACT-39](shared/actions/ACT-39-report-and-export-year-choices.md) | Confirmed | ReportYearsOf | Reports include next year, exports start with this year and inventory can extend to a requested future year. |
| [ACT-40](shared/actions/ACT-40-export-selection.md) | Confirmed | UnmarshalText | The 1,000-entry cap counts positive parsed IDs before SQL IN collapses duplicates. |
| [ACT-41](shared/actions/ACT-41-attachment-archive-coverage.md) | Confirmed | expensesExport | The map uses expense IDs as keys, so four files across two expenses still cover only two. |
| [ACT-42](shared/actions/ACT-42-archive-name-collisions.md) | Confirmed | unique | The case-folded lookup rechecks each suffix from 2 before reserving an archive name. |
| [ACT-43](shared/actions/ACT-43-document-export-amounts.md) | Confirmed | invoiceTable | The two currency columns use stored values. Remaining is taken from the invoice separately. |
| [ACT-44](shared/actions/ACT-44-annual-spreadsheet-percentages.md) | Confirmed | YearReportSheet | optionalNumber preserves numeric zero and handles missing growth separately from equal years. |
| [ACT-45](shared/actions/ACT-45-vat-workbook-zero-handling.md) | Updated | filingAmount | A nil integer and a zero-valued document amount become blank through different branches. |
| [ACT-46](shared/actions/ACT-46-expense-schedule-workbook.md) | Confirmed | ExpenseGeneratorsSheet | The query orders by active status without filtering it. A row uses one schedule occurrence. |
| [ACT-47](shared/actions/ACT-47-import-row-positions-and-counts.md) | Confirmed | importDecimal | Only the first decimal comma is replaced. Row indices gain two and stock changes have separate accounting. |
| [ACT-48](shared/actions/ACT-48-inbox-capacity.md) | Confirmed | reserveInboxSpace | The file quota ignores draft count while the badge includes drafts. At 248 files two slots remain. |
| [ACT-49](shared/actions/ACT-49-attachment-size-limits.md) | Confirmed | assertCanAttach | The fifth file can fill the 25 MiB aggregate exactly. MCP compares the raw size against 2 MiB. |
| [ACT-50](shared/actions/ACT-50-recent-draft-ordering.md) | Confirmed | RecentDraftsOf | Stable sorting the invoice-first concatenation preserves type priority at identical save times. |
| [ACT-51](countries/cz/vat/ACT-51-vat-issue-counts.md) | Confirmed | vatPeriodIssues | The issue accumulator increments even when document visibility suppresses the reference. |
| [ACT-52](shared/actions/ACT-52-overdue-webhook-scan.md) | Confirmed | scanOverdueWebhooks | The prior scan day is inclusive. A missing cursor starts at UpdatedAt in the account location. |
| [ACT-53](shared/actions/ACT-53-webhook-retry-time.md) | Confirmed | sendWebhook | The incremented attempt selects the retry delay. Manual requeue clears the count and uses current time. |
| [ACT-54](shared/actions/ACT-54-automatic-email-retries.md) | Confirmed | recordEmailAttempt | The automatic branch checks retries after incrementing attempts and schedules five minutes after the first failure. |
| [ACT-55](shared/actions/ACT-55-autosaved-draft-expiry.md) | Confirmed | PurgeAutosavedDrafts | The strict updated_at comparison excludes exactly seven elapsed days from deletion. |
| [ACT-56](shared/actions/ACT-56-trash-and-webhook-retention.md) | Confirmed | PurgeTrash | Deleted documents use an inclusive 120-day cutoff. Terminal webhooks compare creation time against 60 days. |
| [ACT-57](shared/actions/ACT-57-orphan-file-cleanup.md) | Confirmed | PurgeOrphanFiles | An export reference prevents removal regardless of file age. The 24-hour comparison is strict. |
| [ACT-58](shared/actions/ACT-58-export-expiry.md) | Updated | PurgeExports | The 24-hour pending comparison includes equality. The 90-day deletion comparison excludes equality. |
| [ACT-59](shared/actions/ACT-59-ownership-limits.md) | Confirmed | checkOwnershipLimit | Five existing ownerships block creation. The transfer lookup treats equality with expiry as expired. |
| [ACT-60](shared/actions/ACT-60-token-and-approval-expiry.md) | Confirmed | IssueAccessToken | The bearer token lasts two hours. The approval has a distinct ten-minute expiration check. |
| [ACT-61](shared/actions/ACT-61-offline-access-removal.md) | Confirmed | RestrictConnectedApp | The shorter deadline wins when offline access is removed. Unused client retention starts at registration. |
| [ACT-62](shared/actions/ACT-62-mcp-activity-history.md) | Confirmed | RecordMCPActivity | Prepending followed by removal at zero-based index 10 drops the prior oldest entry in a full list. |
| [ACT-63](shared/actions/ACT-63-mcp-page-bounds.md) | Updated | mcpPage | Zero becomes one and a 26th row detects overflow on an ordinary 25-item page. |
| [ACT-64](shared/actions/ACT-64-inventory-reference-count.md) | Updated | ValidateMCPInventoryLines | Distinct non-null IDs are checked against the selected account after the invoice-section permission guard. |
| [ACT-65](shared/actions/ACT-65-task-scan-revision.md) | Confirmed | ScanTodos | The sum controls a single revision announcement regardless of how many changes it contains. |
| [ACT-66](shared/actions/ACT-66-mcp-deal-amount-and-rate-precision.md) | Confirmed | MCPCreateDeal | Currency precision is checked separately from the six-place exchange rate. Trimming trailing zeros changes acceptance. |
| [ACT-67](shared/actions/ACT-67-mcp-payment-preview-amount-selection.md) | Confirmed | MCPInvoicePaymentPreview | Explicit amount and outstanding are exclusive. The sign check precedes the conversion fallback. |
| [ACT-68](shared/actions/ACT-68-mcp-delivery-timing-preview.md) | Confirmed | MCPMailPreview | Only a strictly later timestamp flips next_delivery to false. Equality remains eligible. |
| [ACT-69](shared/actions/ACT-69-new-expense-date-and-quantity-defaults.md) | Confirmed | ExpensePrefillOf | Calendar-day addition crosses the 2028 leap day and the initial row has unit quantity. |
| [ACT-70](shared/actions/ACT-70-contact-payment-term-limits.md) | Added | ContactForm.Rules | Creating, changing and importing a contact use integer bounds of 0 through 365. The API test saves 30 and rejects 400. |
| [ACT-71](shared/actions/ACT-71-inventory-movement-calendar-filters.md) | Added | InventoryMovesOf | Year and month add independent conditions to moved_on. The API test returns three matches in December 2026. |
| [ACT-72](shared/actions/ACT-72-public-invoice-history-size.md) | Added | invoiceHistory | The public page test shows five of six peers, then all six in portal mode and none under the contact override. |

## BANK

| Rule | Page | Checked | Observation |
|---|---|---|---|
| [BANK-01](shared/banking/BANK-01-opening-balance-precision.md) | Confirmed | openingBalance | FitsCurrency runs before WithPrecision, preserving EUR 123.450 and rejecting a nonzero third digit in 123.451. |
| [BANK-02](shared/banking/BANK-02-bank-and-cash-balances.md) | Confirmed | withLedgerUsage | The ledger query coalesces an empty sum to zero. Signed movements add 170 to the 1000 opening amount and lock the currency. |
| [BANK-03](shared/banking/BANK-03-csv-amount-parsing.md) | Confirmed | ParseAmount | The grouped-number predicate permits 1.234,56 and the closing comma position removes the dot. Parentheses provide the negative sign. |
| [BANK-04](shared/banking/BANK-04-credit-and-debit-columns.md) | Confirmed | amount | The amount column short-circuits. The split path rejects two nonzero values and computes negative absolute debit for −40. |
| [BANK-05](shared/banking/BANK-05-gpc-amounts-and-dates.md) | Confirmed | ParseGPC | The 075 parser takes one-based positions 49 through 60 and splits off two decimals. Code 1 negates and year 99 maps to 1999. |
| [BANK-06](shared/banking/BANK-06-statement-import-counts.md) | Updated | ImportStatementData, autoPair | The two conflict skips count as duplicates. New rows with pairing disabled return PairingNone and increment neither pairing counter. |
| [BANK-07](shared/banking/BANK-07-account-matching-tolerance.md) | Updated | paymentAdjustmentLimit, adjustmentLimitIn | The country capability must match the currency before the limit applies. A CZK allowance does not transfer to EUR. |
| [BANK-08](shared/banking/BANK-08-unique-automatic-payment-pairing.md) | Updated | matchTarget, autoPair | A second qualifying row clears the unique candidate. Incoming and outgoing account switches independently gate this lookup. |
| [BANK-09](shared/banking/BANK-09-account-usage-checks.md) | Confirmed | BankAccountUsage, RefuseCurrencyChange | The raw invoice count includes both drafts. Only the movement count controls currency locking, while both counts affect bank deletion. |
| [BANK-10](shared/banking/BANK-10-bank-account-selection-by-currency.md) | Confirmed | PickBankAccount, ActiveBankAccounts | Active bank rows order by default descending then ID. Currency preference finds EUR 4 before 9, otherwise default 7 leads. |

## CZ

| Rule | Page | Checked | Observation |
|---|---|---|---|
| [CZ-01](countries/cz/vat/CZ-01-turnover-gauge-angle.md) | Updated | Gauge | Clamps before multiplication, so 75 gives 135 degrees and 150 stops at 180. Clarified test scope. |
| [CZ-02](countries/cz/vat/CZ-02-vat-statement-quarter-grouping.md) | Updated | Index quarter filter | April maps to Q2 and missing month falls back to Q1. Replaced unrelated turnover references. |

## DATE

| Rule | Page | Checked | Observation |
|---|---|---|---|
| [DATE-01](shared/schedules/DATE-01-document-due-dates.md) | Confirmed | buildInvoice, issueFromGenerator | The normal invoice derives dueOn from the issue date unless overridden. Both generation paths use on.AddDays, so 28 December plus seven crosses the year. |
| [DATE-02](shared/schedules/DATE-02-quote-expiration.md) | Confirmed | BuildEstimate | pickPtr prefers explicit and existing expiry dates before the AddMonths(1) fallback from 15 March to 15 April. |
| [DATE-03](shared/schedules/DATE-03-invoice-due-and-overdue-days.md) | Confirmed | OverdueDays | The Unpaid and DisplayOverdue guards differ, and DaysUntil reverses its operands for the positive three-day overdue count. |
| [DATE-04](shared/schedules/DATE-04-monthly-recurrence-alignment.md) | Updated | First | First and Schedule.Next preserve a requested day of 31 through February, restoring 31 in March only after a month end. |
| [DATE-05](shared/schedules/DATE-05-resuming-a-schedule.md) | Confirmed | generatorResumeOn, expenseGeneratorResumeOn | Both resume loops stop at equality with today. The expense loop advances its occurrence counter for January and February. |
| [DATE-06](shared/schedules/DATE-06-overlapping-forecast-windows.md) | Confirmed | horizonsOf | The three horizon cutoffs include December 30 when today is December 1 because next30Days adds 29 days. |
| [DATE-07](shared/schedules/DATE-07-date-tokens-in-templates.md) | Updated | FillDateVariables | The date token regex allows a signed one-to-three-digit offset. Day addition rolls into January while the year token adds one to 2026. |
| [DATE-08](shared/schedules/DATE-08-invoice-reminder-eligibility.md) | Confirmed | reminderInvoices | The sent query uses an inclusive range ending May 13. The overdue branch accepts May 8 by the less-than-or-equal predicate. |
| [DATE-09](shared/schedules/DATE-09-repeat-reminder-spacing.md) | Updated | SendReminders, remindersExhausted | The six-day cutoff applies before both repeat and exhaustion checks. The exhaustion event suppresses another task. |
| [DATE-10](shared/schedules/DATE-10-expense-reminder-date.md) | Confirmed | ScanTodos | The expense query uses exact equality with today plus three and filters for open records with reminders enabled. |
| [DATE-11](shared/schedules/DATE-11-list-period-boundaries.md) | Confirmed | Range | Quarter two starts in April by integer division. The July boundary is exclusive and the displayed end subtracts one day. |
| [DATE-12](shared/schedules/DATE-12-export-period-boundaries.md) | Confirmed | exportRange | An inclusive quarter-three export ends September 30. A custom period missing one endpoint uses its year-1900 or year-2999 sentinel. |
| [DATE-13](shared/schedules/DATE-13-reminder-offset-and-clock-limits.md) | Confirmed | Rules, HalfHourPattern | Both reminder day limits include 60. The anchored time pattern accepts 08:30 and rejects 08:15. |
| [DATE-14](shared/schedules/DATE-14-recurrence-interval-and-payment-term-bounds.md) | Confirmed | generatorRules, expenseGeneratorRules | The invoice period cap admits 1000 and the expense cap stops at 999. Their due limits differ by 634 days. |
| [DATE-15](shared/schedules/DATE-15-recurring-expense-start-and-resume-checks.md) | Updated | StoreExpenseGenerator, updateExpenseGenerator | On a changed schedule the occurrence index becomes one only if the previous occurrence matches the new first date. Other changes preserve the index. |
| [DATE-16](shared/schedules/DATE-16-mcp-invoice-resume-date-preview.md) | Confirmed | MCPPreviewInvoiceSchedule | The preview overrides generatorResumeOn before applying strict Before and After tests, so an explicit June 30 on the end date passes. |

## DOC

| Rule | Page | Checked | Observation |
|---|---|---|---|
| [DOC-01](shared/documents/DOC-01-currency-precision-limits.md) | Confirmed | FitsCurrency | Normalizing trailing zeros before the currency check admits EUR 12.3400 and rejects 12.341. |
| [DOC-02](shared/documents/DOC-02-percentage-point-conversion.md) | Confirmed | ToPercentage | Shifting percentage points by two places takes 7.125 to 0.07125 without retaining trailing zeros. |
| [DOC-03](shared/documents/DOC-03-intermediate-decimal-arithmetic.md) | Confirmed | Add | Matching precision before addition keeps the thousandths in both operand orders. |
| [DOC-04](shared/documents/DOC-04-money-and-quantity-serialization.md) | Confirmed | Money.MarshalJSON | Currency-scale money keeps all three KWD digits while the quantity formatter removes insignificant zeros. |
| [DOC-05](shared/documents/DOC-05-proportional-allocation.md) | Confirmed | ProportionAt | The integer-subunit quotient for EUR 10 divided by three gives 333 cents after rounding. |
| [DOC-06](shared/documents/DOC-06-default-local-currency.md) | Confirmed | DefaultCurrency | The country lookup gives CZK for CZ and EUR for DE. An unsupported region uses the fallback flag. |
| [DOC-07](shared/documents/DOC-07-effective-vat-rates.md) | Confirmed | Regime.VATRates | The effective-day filter excludes disabled rates. The Czech December 2026 list starts with standard 21 and reduced 12. |
| [DOC-08](shared/documents/DOC-08-exchange-rate-lookup.md) | Confirmed | exchangeRateIn | A configured fixed rate short-circuits the daily lookup, so the 25 quote wins over 24.80. |
| [DOC-09](shared/documents/DOC-09-document-exchange-rate.md) | Updated | documentRate | An unchanged currency permits reusing 24.75 when no replacement is supplied. Explicit zero is a different branch. The invoice link now identifies buildInvoice. |
| [DOC-10](shared/documents/DOC-10-billable-and-free-lines.md) | Confirmed | CleanLines | The removal condition needs both an empty description and zero price, preserving named free items. |
| [DOC-11](shared/documents/DOC-11-vat-mode-selection.md) | Confirmed | invoiceCalculation | The special reverse-charge key suppresses supplier VAT without independently checking the parties’ eligibility. |
| [DOC-12](shared/documents/DOC-12-cross-border-zero-rate-classification.md) | Confirmed | zeroRatedKey | Mutual EU membership and customer VAT ID drive the classification without establishing actual cross-border movement. |
| [DOC-13](shared/documents/DOC-13-tax-exclusive-line-totals.md) | Confirmed | lineTotal | Two units at 50 form a base of 100 before the 21% increment. |
| [DOC-14](shared/documents/DOC-14-tax-inclusive-line-bases.md) | Confirmed | NetLines | The aggregate gross 350 divided by 1.21 gives 289.26 even though multiplying the rounded net unit would give 289.30. |
| [DOC-15](shared/documents/DOC-15-vat-groups-and-invoice-totals.md) | Confirmed | totalsOf | The two 33.33 lines contribute 14 VAT together. The second group adds 12 for a gross sum of 192.66. |
| [DOC-16](shared/documents/DOC-16-whole-unit-rounding-after-advances.md) | Confirmed | PrepareOwned | The adjustment applies to 605.18 after the advance, so rounding contributes minus 0.18. |
| [DOC-17](shared/documents/DOC-17-self-assessed-expense-vat.md) | Updated | totalsOf | The self-assessed path retains 21 in tax rows but leaves the supplier obligation at 100. The expense link now identifies buildExpense. |
| [DOC-18](shared/documents/DOC-18-discount-by-vat-rate.md) | Confirmed | DiscountOwned | Separate rate groups yield negative lines of 10 and 5 with their own original percentages. |
| [DOC-19](shared/documents/DOC-19-local-currency-totals.md) | Confirmed | localTotals | The Czech conversion at 25 gives a base of 2500 and recomputed 21% tax of 525. |
| [DOC-20](shared/documents/DOC-20-due-and-expiry-dates.md) | Updated | BuildEstimate | Omitted expiry preserves the existing date on update. Only a new estimate takes the one-month default. |
| [DOC-21](shared/documents/DOC-21-correction-direction.md) | Confirmed | isDebit | A negative copied quantity triggers the credit branch even if positive lines outweigh it. |
| [DOC-22](shared/documents/DOC-22-cumulative-corrections.md) | Confirmed | InvoiceCorrectionSummary | Only earlier eligible corrections enter the prior sum. Adding minus 24.20 and 12.10 to 121 leaves 108.90. |
| [DOC-23](shared/payments/DOC-23-payment-split-across-vat-rates.md) | Confirmed | SplitPayment | The last input group receives the cent left after two shares of 3.33. |
| [DOC-24](shared/payments/DOC-24-tax-document-for-an-advance-payment.md) | Confirmed | taxDocumentForm | The payment date supplies the issue field, so the 121 payment produces a same-day 100 plus 21 document. |
| [DOC-25](shared/payments/DOC-25-unapplied-proforma-payments.md) | Confirmed | advancesFromProforma | Subtracting issued tax documents and the direct draws from 1000 leaves 250. Issued alone does not filter cancellation. |
| [DOC-26](shared/payments/DOC-26-vat-balance-after-advances.md) | Confirmed | AfterDeductions | The subtraction uses the percentage key. Changing rates leaves separate positive and negative groups. |
| [DOC-27](shared/payments/DOC-27-local-settlement-by-vat-group.md) | Updated | balancesAfterAdvances | The Czech settlement converts the positive 60 at 25, while a changed percentage also leaves a separate historical reversal. |
| [DOC-28](shared/payments/DOC-28-payment-defaults-and-direction.md) | Confirmed | recordPaymentAmong | Omission selects the signed outstanding balance of minus 40. An opposite sign is rejected. |
| [DOC-29](shared/payments/DOC-29-bank-movement-amount.md) | Updated | paymentAmountsOf | A supplied account amount is precision-checked even when equal currencies cause the document amount to be booked. |
| [DOC-30](shared/payments/DOC-30-local-value-of-a-payment.md) | Updated | localPaymentAmount | The lookup caps a future payment at today, giving 966.80 instead of 971.40 for the two cited EUR rates. |
| [DOC-31](shared/payments/DOC-31-payment-matching-tolerance.md) | Confirmed | PaymentMatch.Matches | The absolute difference of 1.99 is included at the tolerance boundary for a reversed outgoing sign. |
| [DOC-32](shared/payments/DOC-32-booked-payment-total.md) | Confirmed | syncPaidAmount | Summing survivors after deleting 30 leaves 45. An empty set falls back to zero at the total’s scale. |
| [DOC-33](shared/payments/DOC-33-outstanding-amounts-and-overpayments.md) | Confirmed | createMonetaryColumns | After subtracting 50 in advances from 150, the 110 paid separates into zero outstanding and 10 overpaid. |
| [DOC-34](shared/payments/DOC-34-local-outstanding-balance.md) | Confirmed | createMonetaryColumns | The local branch checks the document balance before converting the remaining 50 at 25 into 1250. |
| [DOC-35](shared/payments/DOC-35-invoice-payment-percentage.md) | Confirmed | keepPaidPercentBelowFullWhileOwed | The 0.01 balance forces the displayed percentage below 100 even when the ratio would round up. |
| [DOC-36](shared/payments/DOC-36-paid-status-determination.md) | Confirmed | Invoice.CoveredBy | The invoice comparison respects the payable sign. Expense coverage reaches the threshold exactly at 60 plus 30. |
| [DOC-37](shared/payments/DOC-37-payment-completion-date.md) | Confirmed | completionDate | Chronological accumulation reaches 100 on 8 May irrespective of the insertion order. |
| [DOC-38](shared/documents/DOC-38-document-previews-and-import-comparison.md) | Confirmed | IsdocTotals.Mismatch | A declared total differing by one cent is enough to flag disagreement when VAT matches. |
| [DOC-39](shared/documents/DOC-39-invoice-tab-counts-and-totals.md) | Confirmed | InvoiceTabsOf | The unpaid aggregation takes remaining amounts of 20 and 30 instead of original totals of 100 and 80. |
| [DOC-40](shared/documents/DOC-40-printed-balances.md) | Confirmed | NewInvoicePage | The page subtracts advances before payments, showing 400 after advances and 250 still due. |
| [DOC-41](shared/documents/DOC-41-printed-monetary-precision.md) | Confirmed | FormatMoney | The printed unit can retain four decimals while the extended 1.234 is rendered at EUR precision. |
| [DOC-42](shared/documents/DOC-42-payment-qr-amount.md) | Updated | Encode | TestEncode accepts both inclusive amount endpoints and rejects an overlong UTF-8 payload even at a valid amount. |
| [DOC-43](shared/documents/DOC-43-electronic-invoice-preparation.md) | Confirmed | toGoblPayment | The 200 deposit and 50 ordinary payment remain distinguishable for downstream export treatment. |
| [DOC-44](shared/payments/DOC-44-payment-removal-and-remaining-coverage.md) | Confirmed | RemoveInvoicePayment | Only the remaining 600 payment covers the invoice on its own. Removing that record reopens the balance. |
| [DOC-45](shared/payments/DOC-45-clearing-all-booked-payments.md) | Confirmed | clearPayments | The bulk reset preserves three places in 0.000 and unpairs imported movements before clearing payment records. |
| [DOC-46](shared/payments/DOC-46-payment-account-currency-eligibility.md) | Updated | paymentAccounts | The picker filters active peers. The booking currency gate allows a matching currency without its own active check. |
| [DOC-47](shared/payments/DOC-47-expense-payment-quote-inputs.md) | Confirmed | ExpensePaymentQuoteOf | A fixed quote of 24.51 overrides the stored 24 and converts the proposed 40 into 980.40. |
| [DOC-48](shared/documents/DOC-48-document-currency-after-payment.md) | Confirmed | updateInvoice | The currency guard tests nonzero paid amount, covering both positive and negative partial balances. |
| [DOC-49](shared/payments/DOC-49-automatic-final-invoice-date.md) | Confirmed | proformaFollowups | The final dates come from the covering day, which remains 15 October after backfilling the earlier payment. |
| [DOC-50](shared/payments/DOC-50-tax-document-eligibility-per-proforma-payment.md) | Updated | splitsIntoTaxDocument | Opposite signs across distinct rate groups prevent automatic splitting despite a positive net total. |
| [DOC-51](shared/payments/DOC-51-advance-tax-document-edit-limit.md) | Confirmed | buildInvoice | Recalculated total and payable must still agree with the linked payment. Doubling 121 to 242 fails. |
| [DOC-52](shared/payments/DOC-52-rechecking-an-untaxed-advance.md) | Confirmed | verifyUntaxedAdvance | Rechecking 100 less 30 leaves only 70 against the draft’s 80, while equality passes. |
| [DOC-53](shared/payments/DOC-53-tax-document-settlement-count.md) | Confirmed | settleTaxDocuments | The claimed row count must match the requested documents, so a conflicting claim prevents a partial settlement. |
| [DOC-54](shared/documents/DOC-54-vat-selection-in-expense-isdoc-exports.md) | Updated | ExpenseIsdoc | The export rebuild uses current payer status or transferred liability and can strip 21 VAT from a recorded 121. |

## MOD

| Rule | Page | Checked | Observation |
|---|---|---|---|
| [MOD-01](shared/models/MOD-01-inventory-price-precision.md) | Confirmed | FitsInventoryPrice | The strict magnitude check excludes 100 billion. The scale check independently excludes six places. |
| [MOD-02](shared/models/MOD-02-inventory-movement-scale-and-direction.md) | Confirmed | InventoryMove.Direction | A negative quantity is outbound and zero follows the inbound branch. Movement columns have different quantity and cost scales. |
| [MOD-03](shared/models/MOD-03-exchange-rate-storage.md) | Confirmed | createBankAccountsTables | A 14,6 rate allows eight whole digits versus twelve in the 18,6 document and deal columns. |
| [MOD-04](shared/models/MOD-04-vat-rate-representation.md) | Confirmed | VatRate.plain | Fractional zero trimming followed by decimal-point removal turns 12.500000 into 12.5. |
| [MOD-05](countries/cz/banking/MOD-05-historical-czech-payment-references.md) | Updated | keepCzechPaymentReferencesDigits | The migration test verifies 11 digits become null for CZ while the German contact keeps the original value. |
| [MOD-06](countries/cz/income-tax/MOD-06-tax-form-boundaries.md) | Confirmed | TaxDeductions.Rules | Each item list has its own 20-entry bound. A 21st gift fails independent of other categories. |
| [MOD-07](countries/cz/eet/MOD-07-czech-tax-amount-storage.md) | Confirmed | createEetTables | The 14,2 field leaves 12 whole digits. Invoice totals instead use unrestricted numeric. |
| [MOD-08](shared/models/MOD-08-movement-direction-and-pairing.md) | Confirmed | BankMovement.Incoming | A positive amount sets incoming. Missing both links reopens pairing only under the imported movement predicate. |
| [MOD-09](shared/models/MOD-09-company-business-day.md) | Updated | AccountLocation | The context location controls calendar rollover, giving Prague 2 January at 23:30 UTC on 1 January. Both the location fallback and Today are linked. |
| [MOD-10](shared/models/MOD-10-report-query-period-bounds.md) | Confirmed | PeriodQuery.Rules | Year 2101 exceeds MaxYear. A zero period number bypasses validation and the handler selects the current period. |
| [MOD-11](shared/models/MOD-11-quote-status-date.md) | Confirmed | Estimate.DisplayStatus | The expiry check is strict and occurs after draft and non-open overrides, so the first expired day is May 6. |
| [MOD-12](shared/models/MOD-12-invoice-payment-and-due-flags.md) | Confirmed | Invoice.Unpaid | A draft cannot be unpaid. April 1 plus ten days is April 11, so April 12 is custom. |
| [MOD-13](shared/models/MOD-13-invoice-tab-membership.md) | Confirmed | WithoutInvoicedProformas | Filtering the referencing invoice by deletion and type still allows a draft final invoice to hide a proforma. |
| [MOD-14](shared/models/MOD-14-expense-overdue-state.md) | Confirmed | Expense.DisplayStatus | The paid check comes before the due-date comparison. A nil due date misses the overdue branch. |
| [MOD-15](shared/models/MOD-15-expense-month-window.md) | Confirmed | InMonth | The exclusive next-month boundary includes leap day but excludes March 1. |
| [MOD-16](shared/models/MOD-16-recurring-invoice-state.md) | Confirmed | Generator.Finished | The next occurrence must be later than the end date. Equality leaves an active schedule unfinished. |
| [MOD-17](shared/models/MOD-17-change-window-bounds.md) | Confirmed | within | Both ends are inclusive and supplied creation and update constraints combine, allowing a shared noon boundary. |
| [MOD-18](shared/models/MOD-18-dashboard-cell-bounds.md) | Confirmed | DashboardCell.Rules | Width two reduces the last permitted x from one to zero while height stays bounded at six. |
| [MOD-19](shared/models/MOD-19-plan-preview-defaults.md) | Confirmed | GoalsQuery.Rules | The plan handler uses +5 and minus 5 only for missing percentages, retaining explicit zero. |
| [MOD-20](shared/models/MOD-20-recent-bank-movements.md) | Confirmed | RecentLedgerMovements | The ten-entry limit applies per account and descending ID breaks ties in payment date. |
| [MOD-21](shared/models/MOD-21-email-sending-time-options.md) | Confirmed | sendingTimes | Each loop iteration appends two clock labels. The final pair is 23:00 and 23:30. |
| [MOD-22](countries/cz/income-tax/MOD-22-czech-expense-percentage-choices.md) | Updated | TestTaxSettingsAcceptOnlyTheLegalFlatRates | The feature test asserts 60 by default, all four §7 choices, a saved 40 and a validation error for 50. |

## NUM

| Rule | Page | Checked | Observation |
|---|---|---|---|
| [NUM-01](shared/numbering/NUM-01-number-series-period.md) | Updated | Period | A month token outranks either year token and a format with only a sequence yields an empty period. |
| [NUM-02](shared/numbering/NUM-02-next-available-document-number.md) | Updated | NextNumber | The skip test advances past 2026-0002 and the exhaustion test reports NUMBER_SERIES_FULL after F9. |
| [NUM-03](shared/numbering/NUM-03-automatic-payment-reference.md) | Updated | PaymentReference | The ASCII digit filter runs before the ten-character suffix, yielding 2612345678 from the twelve digits. |

## OPS

| Rule | Page | Checked | Observation |
|---|---|---|---|
| [OPS-01](shared/operations/OPS-01-list-page-sizes.md) | Updated | perPage | Web contacts alone use 50 versus 40 for API contacts. Added the other linked lists to the formula. |
| [OPS-02](shared/operations/OPS-02-invoice-bundle-limits.md) | Confirmed | MaxBulkDocuments | The bundle validator takes 1 to 500 IDs independently of the 5,000 route field cap and 26 MiB upload cap. |
| [OPS-03](shared/operations/OPS-03-bank-statement-upload-limit.md) | Confirmed | maxStatementKilobytes | Both upload validators reference 10 × 1024 KiB, so 10,240 KiB is the inclusive boundary. |
| [OPS-04](shared/operations/OPS-04-inbox-upload-limits.md) | Confirmed | apiInboxBodyLimit | Decoded bytes must fit 4 MiB even when the request body fits the separate 6 MiB bound. |
| [OPS-05](shared/operations/OPS-05-request-rate-buckets.md) | Updated | API and MCP route buckets | API and MCP dispatch have distinct 400/minute buckets and each token route has a separate 10/minute limit. Public invoice and PDF requests share a separate 60-per-minute budget. |
| [OPS-06](shared/operations/OPS-06-mcp-request-timing.md) | Confirmed | streamableHandler and waitForApproval | A progress request adds 90 seconds to 10 seconds. The approval loop polls at 500 ms intervals. |
| [OPS-07](shared/operations/OPS-07-mcp-grant-lifetimes.md) | Confirmed | New and grant insertion | Each company’s offline scope extends its grant to 30 days while the access token remains 15 minutes. |
| [OPS-08](shared/operations/OPS-08-client-metadata-bounds.md) | Confirmed | readMetadata | The extra byte after 32 KiB detects overflow. Registration separately caps 16 KiB. |
| [OPS-09](shared/operations/OPS-09-session-time-windows.md) | Confirmed | within and listSessions | Equality is included for both elapsed confirmation time and last activity cutoff. Selection cookie lasts 400 days. |
| [OPS-10](shared/operations/OPS-10-visit-result-retention.md) | Confirmed | visitFlash | Exactly expired entries are removed. A ninth current result drops the oldest by slicing from index one. |
| [OPS-11](shared/operations/OPS-11-scheduler-intervals.md) | Confirmed | Schedule | EveryFiveMinutes gives twelve nominal slots for retry sweeps, delivery and expired access per hour. |
| [OPS-12](shared/operations/OPS-12-daily-background-jobs.md) | Confirmed | Schedule and RefreshAresContact.JobOptions | Weekday refresh runs at 01:30 and uniqueness applies per contact for 12 hours. |
| [OPS-13](shared/operations/OPS-13-scheduled-mail-batches.md) | Updated | DeliverScheduledEmails.Handle | 201 IDs require three batches at 100. Both delivery jobs use 4 minutes and 15-minute uniqueness. Fixed the source link to emails.go#L20. |
| [OPS-14](shared/operations/OPS-14-export-job-retry-policy.md) | Confirmed | EnqueueExport and JobOptions | 15 seconds plus one minute gives 75 seconds between three tries. Cancellation cleanup has five seconds. |
| [OPS-15](shared/operations/OPS-15-storage-deletion-recovery.md) | Confirmed | Sweep.Handle and Delete.JobOptions | The sweep loops at most 100 times, independent of the six attempts on a deletion job. |
| [OPS-16](shared/operations/OPS-16-webhook-listener-timeout.md) | Confirmed | DeliverWebhook.JobOptions | Two times the ten-second HTTP limit gives a twenty-second listener timeout and five backoffs for six attempts. |
| [OPS-17](shared/operations/OPS-17-dashboard-goal-year.md) | Confirmed | propsOf and ChartPanel | The next-year parameter is based on company today. December 2026 passes 2027 to the goal link. |
| [OPS-18](shared/operations/OPS-18-remote-storage-timeouts.md) | Confirmed | WithServices | S3 connection and total request limits are 5 and 60 seconds respectively, without adding them. |
| [OPS-19](shared/operations/OPS-19-pdf-converter-timeout.md) | Confirmed | gotenberg.New | The client uses a 30-second timeout for each conversion request. |
| [OPS-20](shared/operations/OPS-20-registry-lookup-timeouts.md) | Confirmed | ares.client and CheckVIES | Both registry clients set eight seconds independently of any parent deadline. |
| [OPS-21](countries/cz/currency/OPS-21-exchange-feed-timeout.md) | Confirmed | RateOn | The dated ČNB HTTP request sets three seconds before requesting the daily table. |
| [OPS-22](countries/cz/eet/OPS-22-certificate-request-timeout.md) | Confirmed | caeet request | The timeout wrapper uses 30 seconds, preserving any shorter parent deadline. |
| [OPS-23](countries/cz/eet/OPS-23-sale-delivery-job-timeout.md) | Confirmed | SendEetSale.JobOptions | The queue runs one one-minute attempt. Subsequent application retries are outside that queue policy. |

## REP

| Rule | Page | Checked | Observation |
|---|---|---|---|
| [REP-01](shared/reports/REP-01-report-date-and-vat-basis.md) | Confirmed | ReportOptionsOf, documentDate | The default basis selects issued_on and the taxable branch coalesces supply date with issue date. March and February each show 100 under their respective bases. |
| [REP-02](shared/reports/REP-02-invoiced-income.md) | Confirmed | incomeEntries, invoiceAmounts | The signed correction subtracts 121 gross and 100 net. The VAT-only branch adds tax documents and checks post-advance rows. |
| [REP-03](shared/reports/REP-03-reportable-expenses.md) | Confirmed | expenseEntries, expenseAmounts | The tax_deductible predicate applies to whole expenses except cash flow. A mixed bill cannot represent the private portion separately under §§24–25. |
| [REP-04](shared/reports/REP-04-expenses-after-deductible-vat.md) | Confirmed | expenseAmounts, deductibleExpenseVat | The SQL percentage gives a deduction of 126 from 210 at 60%. It lacks the selected-car input cap in §72(3). |
| [REP-05](shared/reports/REP-05-cash-receipts-and-payments.md) | Updated | paymentEntries, paymentAmountsOf | The January payment query takes the stored local 1000 for the December pro forma. It cannot independently enforce the annual currency method. |
| [REP-06](shared/reports/REP-06-vat-allocated-to-partial-payments.md) | Confirmed | SplitLocalPayment | Clamping the running sum at VAT 210 changes covered VAT from 150 to 210, leaving 40 net from the new 100. |
| [REP-07](shared/reports/REP-07-linked-payment-tax-source.md) | Confirmed | paymentVAT, paymentEntries | A linked payment uses the tax document VAT with zero prior coverage. The unlinked VAT-first branch can allocate 42 instead of 21 to a 121 advance. |
| [REP-08](shared/reports/REP-08-paid-cost-after-partial-vat-deduction.md) | Confirmed | selfAssessedCost, paymentEntries | A 40 percent share of 105 adds 42. Rounding two halves of 0.21 independently gives 0.22 without reconciliation. |
| [REP-09](shared/reports/REP-09-annual-report-windows.md) | Confirmed | reportKeys | The quarter key generator starts two years back and emits twelve keys. The first 2024 quarter compares with 2023 Q1. |
| [REP-10](shared/reports/REP-10-rounded-report-rows-and-totals.md) | Confirmed | Year | Year adds rounded row components. Two independently rounded 10.005 incomes total 20.02 and the years view clears prior totals. |
| [REP-11](shared/reports/REP-11-year-over-year-change.md) | Confirmed | percent | The prior denominator uses magnitude, giving positive 75 percent for −200 to −50 and no percentage for zero. |
| [REP-12](shared/reports/REP-12-five-year-period-detail.md) | Updated | PeriodReport, periodKey | The detail loop rebuilds each calendar period for five years. February 2024 includes the leap day. |
| [REP-13](shared/reports/REP-13-primary-report-tag.md) | Confirmed | tagColumn | The tag CASE selects the requested tag when present, otherwise the first ordered ID. This avoids counting 500 under both tags. |
| [REP-14](shared/reports/REP-14-positive-tag-shares.md) | Confirmed | tagSums | The positive-only denominator is 300. The −50 group contributes zero and the remaining shares round to tenths. |
| [REP-15](shared/reports/REP-15-tagged-document-totals.md) | Confirmed | Tag | Tag detail consolidates by kind and ID, keeping March 20 and adding the two payments to 100. |
| [REP-16](shared/reports/REP-16-suggested-monthly-plan.md) | Confirmed | GoalPlansOf, adjust | Monthly rounds before adjust applies the percentage. Rescale to zero places takes 137.50 to 138 and negative targets become zero. |
| [REP-17](shared/reports/REP-17-planned-and-actual-profit.md) | Confirmed | GoalsOf | The twelve-month goal calculation subtracts expenses separately, yielding plan profit 600 and actual profit 450. |
| [REP-18](shared/reports/REP-18-goal-difference-and-fulfilment.md) | Confirmed | row | The lessIsBetter branch marks expenses of 240 against 200 behind at 120 percent. A zero plan has no ratio. |
| [REP-19](shared/reports/REP-19-mcp-report-totals.md) | Confirmed | report, MCPTagBreakdownOf | MCP tag ordering uses ID and totals precede pagination. Entries 2 and 7 therefore retain a combined 200. |
| [REP-20](countries/cz/vat/REP-20-annual-vat-turnover-source.md) | Confirmed | turnoverQuery, Turnover | The taxable-date window and invoice type filter include an occasional fixed-asset sale, contrary to the documented §4a(3) exclusion. |
| [REP-21](countries/cz/vat/REP-21-turnover-after-reverse-charge.md) | Confirmed | Turnover, VatThresholdInvoicesOf | Reverse charge takes precedence over abroad. Subtracting 100 from 1200 retains the 300 foreign amount regardless of place of supply. |
| [REP-22](countries/cz/vat/REP-22-turnover-limit-progress.md) | Confirmed | turnoverOf, Turnover | The strict threshold comparison stays false at equality while share reaches 100. The second default is 500 below §6(2). |
| [REP-23](shared/reports/REP-23-dashboard-period-and-unpaid-values.md) | Confirmed | DashboardChartOf, unpaidInvoiceEntries | Half the 1210 gross balance corresponds to 500 net. The unpaid branch groups this balance by issue date. |
| [REP-24](shared/reports/REP-24-unpaid-and-overdue-cards.md) | Confirmed | UnpaidOverviewOf, owedSums | A negative balance of −80 becomes a positive refund and a due date of today misses the strict overdue predicate. |
| [REP-25](shared/reports/REP-25-account-balance-and-freshness.md) | Confirmed | BankBalancesOf | The account join sums signed movements to EUR 1160 and greatest selects the later movement timestamp. |
| [REP-26](shared/reports/REP-26-thirty-day-cash-flow-forecast.md) | Confirmed | CashflowForecastOf, CashflowOf | Weekly spans cover 7, 7, 7 and 9 days. The overdue 200 remains separate from the 600 net forecast. |
| [REP-27](shared/reports/REP-27-scheduled-cash-flow-dates.md) | Confirmed | CashflowForecastOf | The occurrence counter advances before terms shift a June 28 issue to a July 5 cash date outside the window. |
| [REP-28](shared/reports/REP-28-recurring-plan-totals.md) | Confirmed | RecurringTotals | Separate occurrence multipliers give gross 3 × 121 + 2 × 60 = 483 across five issues. |
| [REP-29](shared/reports/REP-29-contact-ranking-order.md) | Confirmed | Add, MCPRankingsOf | Grouping by nonzero contact ID combines 500 and −100 before ranking that 400 behind 450. |
| [REP-30](shared/reports/REP-30-customer-revenue-ranking.md) | Confirmed | rankingRows, Customer | The linked pro forma condition subtracts the converted 300 from net 1000. The paid-only branch supplies no advance. |
| [REP-31](shared/reports/REP-31-net-debtor-ranking.md) | Confirmed | Debtor | Debtor weighting uses payable over total, giving 300 on 363 payable. A zero total falls back to local net. |
| [REP-32](shared/reports/REP-32-supplier-and-creditor-rankings.md) | Confirmed | rankingRows | The creditor query selects the full deductible subtotal of 500 regardless of the unpaid remainder of 105. |
| [REP-33](shared/reports/REP-33-contact-revenue-and-spending-history.md) | Confirmed | ContactOverviewOf | The issue-date chart isolates 2026 net 200 and lifetime aggregation retains both documents at gross 363. |
| [REP-34](shared/reports/REP-34-average-payment-delay.md) | Confirmed | ContactOverviewOf | SQL averages signed payment delays over all paid dates. Four days early and eight late produce two days. |
| [REP-35](shared/reports/REP-35-contacts-overdue-for-a-new-invoice.md) | Confirmed | latelyUninvoicedQuery | The strict interval comparison uses the unrounded span and excludes the two-year boundary. Sixteen days exceeds fifteen. |
| [REP-36](shared/reports/REP-36-contact-section-totals.md) | Confirmed | ContactInvoiceSectionOf, ContactExpenseSectionOf | countAndSum runs before Limit, so the two visible rows retain the three-record subtotal of 600. |
| [REP-37](shared/reports/REP-37-invoice-tab-counters.md) | Confirmed | InvoiceTabsOf | The recent filter applies to All while Unpaid uses remaining_local, producing 1210 and 210 for the same record. |
| [REP-38](shared/reports/REP-38-estimate-and-expense-tabs.md) | Confirmed | EstimateSummaryOf, ExpenseSummaryOf | The default-period check suppresses the twelve-month cutoff when dates are supplied. Recent paid expenses sum to 200. |
| [REP-39](shared/reports/REP-39-bulk-selection-total.md) | Updated | Rules, selectionOf | The selection query limits requests to 500 IDs and uses issued scope with SQL IN. A draft cannot increase the two-record total of 350. |
| [REP-40](shared/reports/REP-40-deal-currency-conversion.md) | Confirmed | dealAmounts, LocalDealAmount | Rescaling source amount and rate before conversion gives 310.02344704 and local rounding gives 310.02. |
| [REP-41](shared/reports/REP-41-pipeline-stage-value.md) | Confirmed | DealBoardOf | Pipeline and open-state predicates exclude the closed 900. The two open local amounts sum to 1600. |
| [REP-42](shared/inventory/REP-42-stock-level-and-recent-movement.md) | Updated | inventoryRows | The low-stock comparison includes equality at five. The recent movement predicates have a lower date bound only. |
| [REP-43](shared/inventory/REP-43-negative-stock-guard.md) | Confirmed | assertNotBelowZero | The protected-item sum compares against zero after the change. Three minus four triggers the negative-stock check. |
| [REP-44](shared/inventory/REP-44-dated-stocktake-and-import-adjustments.md) | Updated | stockLevelsOn, saveInventoryRows | The import SQL computes 11 minus 8 and selects the purchase price for the resulting receipt. Zero differences insert nothing. |
| [REP-45](shared/inventory/REP-45-manual-inventory-movement.md) | Updated | moveValues, InventoryLocalPriceOf | Movement direction negates the three units. The editable local quote multiplies EUR 4.20 by 25 to give 105. |
| [REP-46](shared/inventory/REP-46-stock-changes-from-documents.md) | Updated | syncInvoiceStock, syncExpenseStock | The two stock queries use opposite quantity signs and same-company item joins. Both convert net unit price 12 to 300. |
| [REP-47](shared/inventory/REP-47-moving-average-acquisition-cost.md) | Confirmed | Value, syncExpenseStock | The opening-first sort and cumulative 75 cost give average five. Stock-line conversion lacks a separate allocation for acquisition freight. |
| [REP-48](shared/inventory/REP-48-stock-valuation-after-issues.md) | Confirmed | Value, MCPInventoryItemOf | Issues preserve the average of five, giving 55 cost on eleven units. The valuation fields cannot represent selling costs or impairment. |
| [REP-49](shared/inventory/REP-49-unit-margin-and-percentage.md) | Updated | Value, margin | Margin uses the unrounded difference and retail as denominator. Seven divided by twenty gives 35.0 percent. |
| [REP-50](shared/inventory/REP-50-monthly-movement-margin.md) | Updated | Value, InventoryMovesOverviewOf | Eligible issues yield profit 22 on revenue 40. Quantity totals include issues without known cost, unlike the 55 percent ratio. |
| [REP-51](shared/inventory/REP-51-opening-stock-movement.md) | Confirmed | Rules, StoreInventoryItem | A nonzero opening stock of four stores one movement at unit price 7.50. The valuation multiplies to 30. |
| [REP-52](shared/inventory/REP-52-inventory-cleanup-counts.md) | Confirmed | clearItems | Cleanup counts newly archived returned IDs separately from deletions. The previously archived item does not increase the count. |
| [REP-53](shared/inventory/REP-53-stock-decreases-after-document-edits.md) | Confirmed | syncStockMoves, stockLevels | Only the reduced balance for B enters the protected stock check. The increase at A does not block the edit. |
| [REP-54](shared/inventory/REP-54-movement-quantity-and-batch-bounds.md) | Confirmed | Rules, Rules | The quantity floor is 0.001 across create, batch and edit. The batch limit is inclusive at 200. |
| [REP-55](shared/inventory/REP-55-mcp-stock-movement-precision.md) | Confirmed | MCPRecordInventoryMove, Rules | Scale is checked after trimming zeros. Quantity 1.2300 passes and 1.2301 triggers INVALID_MOVEMENT_QUANTITY. |
| [REP-56](shared/inventory/REP-56-inventory-suggestion-prices-by-document-and-currency.md) | Confirmed | InventorySuggestionsOf, Render | Expense suggestions start from purchase price but the foreign retail loop can override it with EUR 8.50, with the last match winning. |
| [REP-57](shared/inventory/REP-57-catalogue-unit-price-precision-and-foreign-entries.md) | Confirmed | inventoryPrice, foreignPrices | A nonfitting 100.125 unit price is retained. Blank and local currency alternatives are filtered without deduplication. |
| [REP-58](shared/inventory/REP-58-inventory-csv-and-dated-stocktake-quantities.md) | Confirmed | stockLevelsOn, plainNumber | The snapshot applies its date cutoff and the CSV omits it, so the March 3 issue changes only the CSV from five to three. |
| [REP-59](shared/inventory/REP-59-imported-stock-creation-and-blank-price-cells.md) | Confirmed | parseInventoryRecord, ImportInventory | The quantity pointer distinguishes zero stock from a missing quantity. Only the nonzero three-unit row posts an opening movement. |
| [REP-60](shared/inventory/REP-60-stock-movement-edit-and-copy-defaults.md) | Confirmed | InventoryMoveValuesOf, inventoryMoveFormOf | The edit path takes the absolute 2.5 quantity and restores the foreign and native prices. Copy keeps the current date. |
| [REP-61](shared/inventory/REP-61-monthly-stock-movement-grouping.md) | Confirmed | InventoryMovesOverviewOf, Value | The month filter counts the three February rows while January history feeds average cost. The two issues sum to −4. |
| [REP-62](shared/reports/REP-62-monthly-goal-storage-and-precision.md) | Confirmed | Rules, SaveGoals | The zero-row skip also checks the trimmed note. KWD precision retains the 0.207 difference and a note-only row survives. |
| [REP-63](shared/reports/REP-63-mcp-report-period-validation.md) | Updated | period, MinYear, MaxYear | The year check returns ErrYearNotFound before period validation. Adding month four to Q2 takes the distinct INVALID_REPORT_PERIOD path. |

## SUP

| Rule | Page | Checked | Observation |
|---|---|---|---|
| [SUP-01](shared/services/SUP-01-currency-inheritance-in-arithmetic.md) | Confirmed | Money.Plus and Money.Minus | An empty left unit inherits KWD, retaining three places through Numeric. Neither path performs FX. |
| [SUP-02](shared/services/SUP-02-precision-at-equal-limits.md) | Confirmed | Min and Max | Strict comparisons return the second operand on equality, preserving the five-place representation. |
| [SUP-03](shared/services/SUP-03-pricing-regime-fallback.md) | Confirmed | Calculation.country and pricingInvoice | An explicit cz wins over the supplier. Unsupported regimes clear tax identity for pricing only. |
| [SUP-04](shared/services/SUP-04-document-unit-lookup.md) | Confirmed | setUnits and normalUnit | Trimming and dropping one trailing period resolves HOD. without modifying the quantity. |
| [SUP-05](shared/services/SUP-05-printed-line-detail.md) | Confirmed | linesOf | A VAT payer uses summary.NetUnitPrice, so 121 gross at 21% displays 100 net. Unit names also trigger detail. |
| [SUP-06](shared/services/SUP-06-localized-number-formatting.md) | Confirmed | numberStyle.number | Grouping follows fractional trimming and minimum padding. English 12345.6789 rounds to 12,345.679. |
| [SUP-07](shared/services/SUP-07-amount-spelling.md) | Confirmed | AmountInWords and czScale | KWD 0.307 yields 307/1000. Czech crown fractions use named minor units instead. |
| [SUP-08](shared/services/SUP-08-print-foreground-color.md) | Confirmed | textOn | The 0.45 luminance cutoff selects dark text on white and white on black, also used for invalid input. |
| [SUP-09](shared/services/SUP-09-invoice-theme-sample.md) | Confirmed | ThemeSample | 20 December plus 14 days reaches 3 January while the sample number retains the issue year. |
| [SUP-10](shared/services/SUP-10-pdf-filename-construction.md) | Confirmed | PdfFileName | Sanitizing FA 7/2026 and the example company yields example-studio-FA-7-2026.pdf. |
| [SUP-11](shared/services/SUP-11-payment-code-priority.md) | Confirmed | Registry.PaymentCode and epc.Encode | Previously reproduced 331-byte acceptance and 332-byte refusal. A Czech EUR 4 request selects SPAYD first. |
| [SUP-12](shared/services/SUP-12-payment-reference-limits.md) | Confirmed | PaymentReference.Accepts | Ten Czech digits pass while eleven fail. The CZK 1.99 tolerance belongs to account matching. |
| [SUP-13](shared/services/SUP-13-statement-column-detection.md) | Confirmed | delimiterOf and SuggestColumns | Stable counts break ties in semicolon, comma, tab order and debit labels bypass the general amount match. |
| [SUP-14](shared/services/SUP-14-statement-number-normalization.md) | Updated | ParseAmount | Mixed 1.234,56 strips the thousands dot. Added blank, signed and parenthesized amount handling. |
| [SUP-15](shared/services/SUP-15-statement-date-and-row-handling.md) | Confirmed | ParseDate and CsvLines | CSV uses year 2070 for 70. Dates are validated before amounts, so invalid dates skip rows. |
| [SUP-16](shared/services/SUP-16-csv-movement-identity.md) | Confirmed | csvRow.fingerprint | VS-0012 normalizes to 12. Identical normalized rows get ordinal suffixes starting at 1 per import. |
| [SUP-17](shared/services/SUP-17-gpc-movement-identity-and-account.md) | Updated | ParseGPC and gpcAccount | A 16-digit account separates prefix 19 and adds /0800. Added record tag, sign and exact identity format. |
| [SUP-18](shared/services/SUP-18-spreadsheet-row-mapping.md) | Confirmed | ReadCSV | A short data row gets an empty value under the missing header. Later duplicate keys overwrite earlier cells. |
| [SUP-19](shared/services/SUP-19-spreadsheet-numeric-styles.md) | Confirmed | Cell.csvValue and worksheet | A two-place numeric cell uses style 2 plus one when bold. Decimal-comma replacement only affects CSV. |
| [SUP-20](shared/services/SUP-20-spreadsheet-cell-coordinates.md) | Confirmed | column | Repeated one-based division maps column index 26 to AA and row 4 to 5. |
| [SUP-21](shared/services/SUP-21-number-format-examples.md) | Confirmed | parse and Examples | For width three the last sequence is 999. Examples render 1, 2 and that maximum. |
| [SUP-22](shared/services/SUP-22-existing-document-number-parsing.md) | Confirmed | ParseNumber | The two-digit year takes the issue century and the month is digit-checked without calendar validation. |
| [SUP-23](shared/services/SUP-23-occurrence-anchors-and-month-ends.md) | Updated | Schedule.Occurrence | Restoring the original day gives 31 March after leap February. Added the minimum step and first-day selection. |
| [SUP-24](shared/services/SUP-24-local-email-sending-window.md) | Confirmed | NextSendTime | 09:00 is inclusive and 17:00 exclusive. Outside the window, local calendar arithmetic chooses the next start. |
| [SUP-25](shared/services/SUP-25-email-retry-delay.md) | Confirmed | RetryAfter | The two positive retry entries add 5 and 30 minutes, so instant failures starting at 10:00 reach 10:35. |
| [SUP-26](shared/services/SUP-26-webhook-retry-delay.md) | Confirmed | webhooks.RetryAfter | Attempt four selects two hours. Attempts at or above five use the final twelve-hour delay. |
| [SUP-27](shared/services/SUP-27-email-recipient-count.md) | Confirmed | ParseAddresses | The count check precedes syntax validation. Four nonempty tokens exceed MaxCopies even when duplicated. |
| [SUP-28](shared/services/SUP-28-smtp-connection-defaults.md) | Confirmed | PresetFor and DefaultPort | Unknown domains use smtp. plus the domain and 465. The connection deadline is twice the 30-second timeout. |
| [SUP-29](shared/services/SUP-29-unpaired-payment-direction.md) | Confirmed | GroupOf and TodoText | For missing or zero movements digest and feed choose opposite default directions. |
| [SUP-30](shared/services/SUP-30-ares-lookup-formatting.md) | Updated | SearchRegistry, ico and Registry.Search | Six digits are padded to eight and a five-digit postcode splits after digit three. The 100-byte query limit accepts 50 č characters and rejects 51. |
| [SUP-31](shared/services/SUP-31-vat-number-normalization.md) | Confirmed | ParseVatNo | Separators are removed before prefix detection, so Czech digits receive CZ once. |
| [SUP-32](countries/cz/income-tax/SUP-32-current-and-annual-estimate-inputs.md) | Updated | EstimateYear | Current lists independently override annual data. Restricted the side-activity statement to the branch that calculates it. |
| [SUP-33](countries/cz/income-tax/SUP-33-signed-deduction-inputs.md) | Confirmed | sumMoney | Signed 1,000 minus 200 plus zero gives 800. The summation helper has no positivity filter. |
| [SUP-34](countries/cz/income-tax/SUP-34-percentage-expense-caps.md) | Confirmed | earnings.profit | The supported 60% cap is 1,200,000 on income of 3,000,000. Unlisted direct rates bypass the map cap. |
| [SUP-35](countries/cz/income-tax/SUP-35-flat-tax-band-amounts.md) | Confirmed | EstimateYear flat-tax branch | The administration table confirms 5,756 plus 3,306 plus 100 equals 9,162 in 2026. Empty band defaults to first. |
| [SUP-36](countries/cz/income-tax/SUP-36-social-advance-prefill-periods.md) | Updated | socialAdvancePeriods | The January 2026 override of 5,720 ends at the July step, which inherits the minimum 5,005. The ČSSZ reference now uses the public government host. |
| [SUP-37](countries/cz/vat/SUP-37-vat-filing-issue-priority.md) | Updated | Issues and ratesReachFiling | A historical-rate warning cannot coexist with an EU reverse-charge missing-code warning, since issued reverse charges skip rate checks. |
| [SUP-38](countries/cz/vat/SUP-38-eu-vat-grouping-key.md) | Confirmed | splitVatNo and ComputeRecapitulative | Fields strips whitespace but preserves dots. The independent ceilings of 10.10 and 10.20 give 22 rather than the combined 21. |
| [SUP-39](countries/cz/vat/SUP-39-proportional-purchase-reporting.md) | Confirmed | deductibleBands and ComputeControlStatement | The 40% calculation gives 252,000 from 630,000 instead of 168,000 after the 420,000 input cap. |
| [SUP-40](countries/cz/vat/SUP-40-epo-return-presence-flags.md) | Updated | returnXML | Only nonzero rounded fields affect trans. The omitted exempt rental case is distinct from the expressly unresolved sub-crown case. Fixed the source link to vat.go#L433. Form 25 5412, version 22, now supplies the filing instructions. |
| [SUP-41](countries/cz/vat/SUP-41-epo-filer-field-limits.md) | Confirmed | prepareTaxpayer and taxpayer | The 14-character phone limit is enforced after compaction. Surname tokenization has no corresponding given-name width check. |
| [SUP-42](countries/cz/eet/SUP-42-eet-timing-boundaries.md) | Confirmed | Token and Status | The certificate token spans 300 seconds and the body polling delay is interpreted as seconds. |
| [SUP-43](countries/cz/isdoc/SUP-43-isdoc-currency-and-total-selection.md) | Confirmed | Parse | Gross uses pointer presence even at zero. Selecting foreign fields switches both amounts and the rate source. |
| [SUP-44](countries/cz/isdoc/SUP-44-isdoc-foreign-line-recovery.md) | Confirmed | line.documentLine | 12,500 divided by 25 then by 2 gives 250. Missing foreign conversion rejects the local fallback. |
| [SUP-45](countries/cz/isdoc/SUP-45-isdoc-tax-and-unit-defaults.md) | Confirmed | line.documentLine | A header true value preserves the rate. The parsed line cannot distinguish line-level applicability at zero. |
| [SUP-46](countries/cz/isdoc/SUP-46-isdoc-export-currency-fields.md) | Confirmed | isdoc.Write | Header VAT applicability scans for VAT categories, but line XML omits the explicit false flag required on a non-tax invoice. |
| [SUP-47](countries/cz/isdoc/SUP-47-isdoc-document-identity.md) | Confirmed | DocumentUUID and Write | Fallback identity omits registration number, allowing identical names, dates and invoice codes to collide. |
| [SUP-48](countries/cz/isdoc/SUP-48-isdoc-line-rates-and-unit-prices.md) | Confirmed | Write line percentage | 12.04 rounds to 12.0 and serializes as 12 while the subtotal keeps 12.04. |
| [SUP-49](countries/cz/isdoc/SUP-49-isdoc-credit-note-signs.md) | Confirmed | Write and amountPair | A negative-price credit reverses both prices rather than quantity and exports gross 1,210 for two units. |
| [SUP-50](countries/cz/isdoc/SUP-50-isdoc-local-totals-after-advances.md) | Confirmed | documentMoney | 40 times 24 plus 60 times 25 rebuilds 2,460 local billed base. Ordinary payments do not count as deposits. |
| [SUP-51](countries/cz/isdoc/SUP-51-isdoc-payment-instructions.md) | Confirmed | Write PaymentMeans | The first due date receives the entire local payable, combining two 605 installments into a single 1,210 instruction. |
| [SUP-52](shared/services/SUP-52-report-query-windows.md) | Confirmed | YearWindow and PeriodWindow | Monthly 2026 reads January 2025 onward. The comparison window uses current year minus four through current year. |
| [SUP-53](shared/services/SUP-53-adjacent-payment-aggregation.md) | Confirmed | AppendByDateOwned | Only adjacent equal dates merge. Exact 10.005 minus 0.002 yields 10.003. |
| [SUP-54](shared/services/SUP-54-tag-and-document-order.md) | Confirmed | tagSums and Tag | Untagged sorts first. Combined activity of 130 ranks above 120 despite lower income. |
| [SUP-55](shared/services/SUP-55-ranking-ties-and-limits.md) | Updated | Ranking.Rows | Added the omitted nonpositive filter and key fallback. Positive rounded ties preserve insertion order. |
| [SUP-56](shared/services/SUP-56-missing-versus-zero-plan-adjustment.md) | Confirmed | adjust and Monthly | Explicit 0% changes 1,000.40 to 1,000, while no percentage preserves cents and both retain annual actuals. |
| [SUP-57](shared/services/SUP-57-cash-flow-interval-rounding.md) | Confirmed | CashflowOf | Two rounded interval inflows of 10.01 total 20.02. The overdue bucket excludes the start date. |
| [SUP-58](shared/services/SUP-58-inventory-period-filters.md) | Confirmed | inventory.Value | All history contributes to stock of 7. Filtering to the issue yields period quantities 0 and −3. |
| [SUP-59](shared/services/SUP-59-recurring-report-keys-and-counts.md) | Confirmed | RecurringTotals | Count-weighted net of two times 100 plus three times 50 equals 350 and only supplied keys appear. |

## TAX

| Rule | Page | Checked | Observation |
|---|---|---|---|
| [TAX-01](countries/cz/income-tax/TAX-01-income-tax-estimate-period.md) | Confirmed | TaxEstimateOf | June 15 includes 400 before the subsequent 600, six months elapsed and 1,000 annual. |
| [TAX-02](countries/cz/income-tax/TAX-02-income-and-expense-recognition.md) | Confirmed | TaxEstimateOf | ReportIssued for double entry leaves a December service invoiced on January 5 outside the prior year. |
| [TAX-03](countries/cz/income-tax/TAX-03-percentage-expense-allowance.md) | Confirmed | earnings.profit | The 60% deduction reaches its 1.2M ceiling on 2.1M income, leaving 900k without mixed-activity splitting. |
| [TAX-04](countries/cz/income-tax/TAX-04-saved-deduction-amounts.md) | Confirmed | positive | Only positive 500 and 900 survive the input filter and contribute 1,400. |
| [TAX-05](countries/cz/income-tax/TAX-05-gift-deduction-threshold.md) | Confirmed | taxBase | An 801 gift exceeds 2% of the business base of 40,000 but may fail against the combined 100,000. |
| [TAX-06](countries/cz/income-tax/TAX-06-housing-loan-interest.md) | Confirmed | mortgageInterest | Two six-month terms use max(6,6), restricting the deduction to 75,000 even for successive loans. |
| [TAX-07](countries/cz/income-tax/TAX-07-retirement-and-care-deductions.md) | Confirmed | taxBase | Retirement inputs of 30k and 20k share the 48k annual limit after eligibility. |
| [TAX-08](countries/cz/income-tax/TAX-08-taxable-base-rounding.md) | Confirmed | floorHundreds | 100,099.99 less 10,000 becomes 90,000 after flooring the nonnegative base. |
| [TAX-09](countries/cz/income-tax/TAX-09-progressive-personal-income-tax.md) | Confirmed | incomeTax | 2026 marginal tax on 1,762,812 plus 88 reaches 264,442.04 before the whole-crown ceiling. |
| [TAX-10](countries/cz/income-tax/TAX-10-personal-and-spouse-credits.md) | Confirmed | incomeTax | 50k less 30,840 and 12,420 leaves 6,740. The 2027 EET credit is absent. |
| [TAX-11](countries/cz/income-tax/TAX-11-child-credits-and-bonus.md) | Updated | EstimateYear and incomeTax | The annual bonus gate sees business receipts of 100k and misses a 40k salary that could satisfy it. Fixed the source link to incometax.go#L191. |
| [TAX-12](countries/cz/income-tax/TAX-12-minimum-insurance-advances.md) | Confirmed | minimums | 48,967 times 35% rounds up to 17,139 before the 29.2% ceiling yields 5,005. |
| [TAX-13](countries/cz/income-tax/TAX-13-social-advance-schedule.md) | Updated | socialAdvancePeriods | The standard minimum switches from 5,720 in June to 5,005 in July 2026. The ČSSZ reference now uses the public government host. |
| [TAX-14](countries/cz/income-tax/TAX-14-insurance-month-counts.md) | Confirmed | insuranceMonths | Leave changes the social count only, retaining the 39,664 health floor instead of 36,358. |
| [TAX-15](countries/cz/income-tax/TAX-15-secondary-activity-participation.md) | Confirmed | socialContribution | Six excluded months remove 6 times 9,794 from the inclusive 117,521 threshold. |
| [TAX-16](countries/cz/income-tax/TAX-16-social-insurance-contribution.md) | Confirmed | socialContribution | 600k at 55% and 29.2% gives 96,360 before the unsupported 21,450 pensioner discount. |
| [TAX-17](countries/cz/income-tax/TAX-17-health-insurance-contribution.md) | Confirmed | healthContribution | Half of 600k exceeds the 293,802 minimum and gives 40,500 health insurance. |
| [TAX-18](countries/cz/income-tax/TAX-18-flat-tax-installments.md) | Confirmed | EstimateYear | The full 12 months overstate April entry where nine 8,716 payments would be 78,444. |
| [TAX-19](countries/cz/income-tax/TAX-19-eet-off-surcharge.md) | Confirmed | EstimateYear | The first 2027 band with EETOff adds 1,400 for a total of 11,061. |
| [TAX-20](countries/cz/income-tax/TAX-20-income-tax-advance-entry.md) | Confirmed | SaveTaxAdvances | The quarterly filter clears a monthly 100 outside March, June, September and December. |
| [TAX-21](countries/cz/income-tax/TAX-21-advances-paid-to-date.md) | Confirmed | advancesByMonth | A duplicate month overwrites its predecessor. Two retained payments of 500 and 700 give 1,200. |
| [TAX-22](countries/cz/income-tax/TAX-22-current-balance-and-annual-shortfall.md) | Confirmed | advances.row | The sign inversion converts 900 paid against 1,200 assessed to 300 due. |
| [TAX-23](countries/cz/vat/TAX-23-vat-filing-document-selection.md) | Confirmed | vatDocuments | A January supply received February 2 enters January because the query has no receipt condition. |
| [TAX-24](countries/cz/vat/TAX-24-monthly-and-quarterly-vat-periods.md) | Confirmed | VatYearOf and periodAttrs | Q1 includes both endpoints. Quarter serialization does not check the legal-person monthly reporting constraint. |
| [TAX-25](countries/cz/vat/TAX-25-vat-partner-region.md) | Confirmed | placeOf | Germany selects EU even for services tied to real estate located in Prague. |
| [TAX-26](countries/cz/vat/TAX-26-vat-rate-bands.md) | Confirmed | classifyRate | 2026 21% and 12% select bands one and two. A historical 10% correction retains band three. |
| [TAX-27](countries/cz/vat/TAX-27-vat-filing-exclusions.md) | Confirmed | Omitted | One missing domestic supplier VAT number omits the whole purchase and leaves the other two. |
| [TAX-28](countries/cz/vat/TAX-28-partial-vat-deduction.md) | Updated | deductibleBands | 50% of 100.05 and 21.01 rounds independently to 50.03 and 10.51. Vehicle classification is absent. Fixed the source link to vat.go#L463 and vat_statements.go#L241. |
| [TAX-29](countries/cz/vat/TAX-29-ordinary-vat-sales.md) | Updated | ComputeReturn | Domestic standard amounts reach line 1. A non-domestic zero base amount routes to 26 regardless of export qualification. Fixed the source link to vat.go#L433. |
| [TAX-30](countries/cz/vat/TAX-30-reverse-charge-sales.md) | Confirmed | issuedReverseCharge | EU code 0 sends 3,500 to 20, while a missing code defaults to services on 21. |
| [TAX-31](countries/cz/vat/TAX-31-reverse-charge-purchases.md) | Confirmed | receivedReverseChargeLines | A standard EU goods acquisition routes 2,000 and 420 to 3. No property-service switch exists. |
| [TAX-32](countries/cz/vat/TAX-32-input-vat-return-lines.md) | Confirmed | ComputeReturn | A domestic 50% share sends 500 and 105 to 40. An identified person bypasses deduction. |
| [TAX-33](countries/cz/vat/TAX-33-vat-return-line-rounding.md) | Confirmed | Return.rounded | 10.25 twice becomes 21 after aggregation. The XML emitter lacks a fourteen-digit bounds check. |
| [TAX-34](countries/cz/vat/TAX-34-vat-payable-or-refundable.md) | Updated | roundedLines.summary | 600 minus 750 gives 150 excess. No traveller refund field reduces line 62. Fixed the source link to epo.go#L305. |
| [TAX-35](countries/cz/vat/TAX-35-control-statement-detail-threshold.md) | Confirmed | ComputeControlStatement | Full gross 12,100 passes the strict 10k threshold before the deductible share changes the B2 amounts. |
| [TAX-36](countries/cz/vat/TAX-36-reverse-charge-control-statement.md) | Confirmed | ComputeControlStatement | A2 contributes 2,000 to C, while a domestic 500 stays B1. The single code prevents splitting A1 rows. |
| [TAX-37](countries/cz/vat/TAX-37-eu-recapitulative-statement.md) | Confirmed | ComputeRecapitulative | Two documents with bases 100.20 and 200.20 increment count twice and ceil once to 301. |
| [TAX-38](countries/cz/vat/TAX-38-vat-overview-by-rate.md) | Confirmed | VATFilingOverview | Two 21% bands of 100 and 200 show the unadjusted 300 and 63, independent of the deductible share. |
| [TAX-39](countries/cz/currency/TAX-39-cnb-rate-per-currency-unit.md) | Confirmed | readRate | 15.375 per 100 yields 0.153750. The seven-day window can include a superseded fixing. |
| [TAX-40](countries/cz/currency/TAX-40-invoice-conversion-into-local-currency.md) | Confirmed | localcurrency.Totals | 100 at 25 plus 21% yields 3,025. Starting from a rounded 0.83 net explains the fixed-gross 25.11 discrepancy. |
| [TAX-41](countries/cz/currency/TAX-41-advance-settlement-in-local-currency.md) | Confirmed | localcurrency.Settlement | Partial refund of 20 at advance rate 25 yields minus 500 and minus 105. Slice position controls allocation. |
| [TAX-42](countries/cz/isdoc/TAX-42-isdoc-exchange-rate-units.md) | Confirmed | exchangeRate.value and foreign | 250 over ten units gives 25. The inverse uses 500 times ten divided by 250. |
| [TAX-43](countries/cz/isdoc/TAX-43-isdoc-unit-price-reconstruction.md) | Updated | line.documentLine | A missing price with net 100 and quantity 3 produces 33.33333 after intermediate division. Added currency fallbacks. |
| [TAX-44](countries/cz/isdoc/TAX-44-isdoc-advance-allocation.md) | Updated | documentMoney | 121.01 minus claimed gross 121 reduces rounding by 0.01. Added the alternate deposit source and foreign regrouping. |
| [TAX-45](countries/cz/isdoc/TAX-45-isdoc-amount-payable.md) | Confirmed | writeTotals | 1,210 less 242 plus 0.50 less 100 reconciles to 868.50. Ordinary payments do not enter deposits. |
| [TAX-46](countries/cz/banking/TAX-46-czech-iban-construction.md) | Confirmed | IBAN | Bank code 0800 with padded 19 and 2000145399 gives check digits 65. |
| [TAX-47](countries/cz/banking/TAX-47-czech-account-validation.md) | Confirmed | validPart | Rightmost weights 2 and 1 map 19 to 11 for both components. The all-zero main account fails separately. |
| [TAX-48](countries/cz/banking/TAX-48-qr-payment-amount.md) | Confirmed | spayd.Encode | 1308.60 fits the ten-character AM limit. 10000000.00 omits AM. |
| [TAX-49](countries/cz/eet/TAX-49-eet-sale-amount.md) | Confirmed | recordsInEet and recordEetSale | The insert uses total_local of 1,000 without subtracting the previously registered 400. |
| [TAX-50](countries/cz/eet/TAX-50-eet-reversal-amount.md) | Confirmed | recordEetStorno | A non-rejected 1,210 sale is negated using cancellation time, with no supplied refund time. |
| [TAX-51](countries/cz/eet/TAX-51-eet-receipt-amount-and-time.md) | Confirmed | eet.Payment | The absolute 250 and refund flag accompany Prague clock time without retaining the DST offset in cal.Time. |
| [TAX-52](countries/cz/eet/TAX-52-eet-delivery-attempts.md) | Confirmed | sendEetSale | A previous count of two marks resend and persists three. Local failures also increment this field. |
| [TAX-53](countries/cz/eet/TAX-53-eet-renewal-window.md) | Confirmed | RenewEetCertificates | The strict upper date comparison includes 29 days and excludes 30. A pending acknowledgement bypasses that comparison. |
| [TAX-54](countries/cz/eet/TAX-54-eet-expiry-warning.md) | Confirmed | warnAboutEetCertificate | Exactly twenty days satisfies the check, and RenewalWarnedAt suppresses a duplicate. |
| [TAX-55](countries/cz/eet/TAX-55-abandoned-eet-sale-cleanup.md) | Updated | PurgeAbandonedEetSales | June 15 removes May 14 but retains May 16. Added the month-end normalization case. |
| [TAX-56](countries/cz/vat/TAX-56-epo-monetary-field-formatting.md) | Confirmed | kc and controlStatementXML | 42.5 serializes as 42.50. A zero A1 base becomes nil despite the required attribute. |
| [TAX-57](countries/cz/isdoc/TAX-57-isdoc-unit-price-precision.md) | Confirmed | linePrice | Five decimal zeros trim only to the currency scale, so CZK 12 remains 12.00. |
| [TAX-58](countries/cz/isdoc/TAX-58-isdoc-credit-note-signs.md) | Confirmed | signOf and Parse | Types 2 and 6 negate the quantity and totals once, turning positive 3 into negative 3. |
| [TAX-59](countries/cz/banking/TAX-59-qr-payment-message-length.md) | Confirmed | spayd.value | NFD and mark removal produce Zlutoucky kun. A space can remain at position 60. |
| [TAX-60](countries/cz/banking/TAX-60-qr-payment-account-and-currency-selection.md) | Confirmed | spayd.Encode | The CZK/EUR gate rejects USD. Fallback IBAN construction does not call the domestic account validator. |
| [TAX-61](countries/cz/eet/TAX-61-eet-identifier-length-checks.md) | Confirmed | UnitFits and assertNumbersFitEet | 303 passes and 0303 fails the first-digit rule. Setup renders the maximum series sequence. |
| [TAX-62](countries/cz/eet/TAX-62-eet-verification-payment.md) | Confirmed | verifyEet | Verify stays true when the unavailable playground flag is cleared for a production request of one crown. |
| [TAX-63](countries/cz/eet/TAX-63-eet-certificate-upload-limits.md) | Confirmed | eetCredentials | The 64 KiB reader consumes up to 65,536 bytes independently of password validation. |
| [TAX-64](countries/cz/isdoc/TAX-64-isdoc-calendar-date-extraction.md) | Confirmed | day | Date-prefix extraction accepts a time suffix and rejects invalid leap day 2026-02-29, excluding expanded years. |
| [TAX-65](countries/cz/isdoc/TAX-65-isdoc-payment-detail-selection.md) | Confirmed | Parse payment loop | A missing details block is skipped. The first populated block joins 123456789 and 0800 before breaking. |
| [TAX-66](countries/cz/income-tax/TAX-66-annual-secondary-activity-indicator.md) | Confirmed | EstimateYear | Two side months qualify only if no active main month exists across the entire year, including December. |
| [TAX-67](countries/cz/eet/TAX-67-recent-eet-sales-selection.md) | Confirmed | LatestEetSalesOf | Sorting equal sold_at values by descending ID retains IDs 7 through 3 under the five-row limit. |
| [TAX-68](countries/cz/vat/TAX-68-epo-date-formatting.md) | Confirmed | epoDate | Byte slices of 2026-04-15 give 15.04.2026 without validating the separators. |
| [TAX-69](countries/cz/vat/TAX-69-epo-address-fields.md) | Confirmed | splitStreet | 12/3 splits into two parts. A fifth orientation digit passes through despite the EPO width. |

## UI

| Rule | Page | Checked | Observation |
|---|---|---|---|
| [UI-01](shared/display/UI-01-money-precision.md) | Updated | currencyPrecision | Currency precision defaults to two places. The USD formatter gives 12.35 and storedDecimalInput caps the fraction at 20. |
| [UI-02](shared/display/UI-02-goal-percentage-input.md) | Confirmed | GoalsEditor | Math.trunc drops the fractional part of −4.8 toward zero. The fallback handles NaN and empty input. |
| [UI-03](shared/display/UI-03-category-sector-angles.md) | Confirmed | PieChart | The positive-only filter excludes −5, leaving a denominator of 80 and angles of 90° and 270°. |
| [UI-04](shared/display/UI-04-readable-axis-steps.md) | Confirmed | niceMax, niceMax | Both chart helpers choose a step of 100 at 380. Their nonpositive defaults differ between 200000 and 100000. |
| [UI-05](shared/display/UI-05-monthly-api-usage.md) | Confirmed | CountAPIRequest | The request upsert increments by company and first of month. The previous bucket crosses the January and February boundary. |
| [UI-06](shared/display/UI-06-company-record-counts.md) | Confirmed | DealFlowCountOf | Separate company-scoped queries count contact rows and deal flows, preserving distinct totals of eight and two. |
| [UI-07](shared/display/UI-07-background-process-health.md) | Confirmed | BackgroundProgressOf | The scheduler check runs first and uses greater-than-or-equal against three minutes, including the exact 11:57 boundary. |

## WEB

| Rule | Page | Checked | Observation |
|---|---|---|---|
| [WEB-01](shared/browser/WEB-01-decimal-entry.md) | Confirmed | decimalString, MovementForm | decimalString removes spaces, changes one comma and returns the raw movement input on invalid text. |
| [WEB-02](shared/browser/WEB-02-payment-amount-equality.md) | Confirmed | canonicalAmount, PaymentForm | sameAmount preserves the minus sign on zero and treats two invalid inputs as equal. |
| [WEB-03](shared/browser/WEB-03-payment-request-fields.md) | Updated | paymentPayload, PaymentFields | paymentPayload includes an account ID if the accounts array and ID are truthy, even when no current account matches. Only matching foreign accounts add account_amount. |
| [WEB-04](shared/browser/WEB-04-expense-payment-quote.md) | Confirmed | PaymentForm | The expense quote uses normalized amount, expense and date to reject a stale 50 quote after a change to 60. |
| [WEB-05](shared/browser/WEB-05-number-and-currency-display.md) | Updated | currencyPrecision, number | storedDecimalInput sets a 20-place cap and preserves the stored minimum separately from the six-place default. |
| [WEB-06](shared/browser/WEB-06-invalid-line-editors.md) | Confirmed | AmountInput, useBlockSave | useBlockSave increments on activation and decrements on cleanup, leaving save blocked at count one. |
| [WEB-07](shared/browser/WEB-07-document-line-editing.md) | Updated | DiscountForm, LinesEditor | Discount normalization happens in the editor before discountQuery copies the fields. Line index two displays as three. |
| [WEB-08](shared/browser/WEB-08-vat-option-matching.md) | Confirmed | rateOptions, VatRateSelect | rateOptions compares numeric values, so 12.00 reuses 12. Clearing the deduction maps to null. |
| [WEB-09](shared/browser/WEB-09-rate-precision-by-view.md) | Confirmed | EstimateForm, CurrencyRateField | Exchange rates use six places in the list and three in details, with a positive-only default in all three editors. |
| [WEB-10](shared/browser/WEB-10-deal-amount-and-rate.md) | Confirmed | dealValues, toDealInput | toDealInput assigns null to an empty amount and forces local currency rate to one. |
| [WEB-11](shared/browser/WEB-11-inventory-quantity-checks.md) | Confirmed | amountText, MoveForm | The batch validity predicate rejects an empty list and any normalized signed zero, independently of server minimums. |
| [WEB-12](shared/browser/WEB-12-movement-price-selection.md) | Confirmed | MoveForm | The movement quote matches price, date and currency. A local movement submits no native price override. |
| [WEB-13](shared/browser/WEB-13-stock-fields-and-display.md) | Updated | payload, InventoryPicker | Item creation alone sends starting quantity. Movement quantity, price and margin formatters cap decimals at three, five and one. |
| [WEB-14](shared/browser/WEB-14-invoice-line-detail.md) | Confirmed | Show, Show | The detailed invoice predicate becomes true for quantity two even without VAT or a named unit. |
| [WEB-15](shared/browser/WEB-15-tax-and-rounding-visibility.md) | Updated | AmountCell, Show | The invoice row checks foreign currency, not customer residence. Any nonzero VAT amount on a local-currency invoice selects the subtotal display. |
| [WEB-16](shared/browser/WEB-16-remaining-payment-actions.md) | Updated | ExpenseRow, Show | The expense list requires permission and two positive balances. The detail condition renders a balance, without itself granting payment permission. |
| [WEB-17](shared/browser/WEB-17-expense-option-count.md) | Confirmed | ExpenseForm, InvoiceForm | Two true flags in the alternate account, payment method and deductibility list give changedOptions equal to two. |
| [WEB-18](shared/browser/WEB-18-calendar-date-input.md) | Confirmed | display, isoDay | The local date parser accepts spaced dotted dates, checks month rollover and zero-pads the ISO month and day. |
| [WEB-19](shared/browser/WEB-19-date-only-formatting.md) | Confirmed | parts, addDays | UTC day construction and addition roll December 31 into January 1 independently of the browser offset. |
| [WEB-20](shared/browser/WEB-20-account-local-event-time.md) | Confirmed | clockParts, useCompanyClock | Company clock helpers use the account zone. The approval expiry intentionally calls browser-local toLocaleString. |
| [WEB-21](shared/browser/WEB-21-report-period-navigation.md) | Confirmed | periodHint, bucketLabel | May selects quarter two. YYYY-Qn and YYYY-MM drilldowns decode period numbers separately. |
| [WEB-22](shared/browser/WEB-22-year-steps-and-row-numbers.md) | Confirmed | YearField, SubjectStats | The toolbar rejects unchanged, fractional and out-of-range years. Ranking labels add one to the index. |
| [WEB-23](shared/browser/WEB-23-month-and-quarter-choices.md) | Confirmed | Create, MONTHS | March is 3m for exports. The VAT grid places month three in quarter one. |
| [WEB-24](shared/browser/WEB-24-payment-term-controls.md) | Updated | Editor, InvoiceForm | Contact terms clear to null and negative numeric entries clamp to zero. Custom document terms are bounded at 365. |
| [WEB-25](shared/browser/WEB-25-recurring-schedule-inputs.md) | Confirmed | RecurringExpenseForm, RecurringExpenseForm | Custom recurrence count zero becomes one. The end control uses the chosen start as its minimum. |
| [WEB-26](shared/browser/WEB-26-reminder-and-sending-controls.md) | Confirmed | SendingWindowFields, SendingWindowFields | The start menu drops its last entry and end drops its first. Reminder text converts to a number or zero. |
| [WEB-27](countries/cz/income-tax/WEB-27-advance-payment-prefill.md) | Updated | initialAmount, Editor | The July social minimum is 5005. Full-month certified incapacity exempts health advances under §7(2), but the fill still sets health. The ČSSZ reference now uses the public government host. |
| [WEB-28](countries/cz/income-tax/WEB-28-deduction-input-limits.md) | Confirmed | amounts, Editor | Nine spouse months leave three other months available because the disabled test uses a strict sum above twelve. |
| [WEB-29](countries/cz/vat/WEB-29-turnover-threshold-controls.md) | Confirmed | whole, LimitsDialog | The second threshold input has min zero and step 1000, making the §6(2) value 2536500 invalid by 500. |
| [WEB-30](shared/browser/WEB-30-number-series-builder.md) | Confirmed | DIGIT_OPTIONS, parseSimple | buildFormat prefixes the joined year, month and counter tokens. parseSimple restricts literals to uppercase ASCII, digits and hyphens. |
| [WEB-31](shared/browser/WEB-31-income-axis-bounds.md) | Confirmed | IncomeChart, IncomeChart | A range of 100 produces step 25. Extending −20 to −25 and 80 to 100 yields six ticks. |
| [WEB-32](shared/browser/WEB-32-income-bar-dimensions.md) | Confirmed | IncomeChart, IncomeChart | A 100-pixel slot with expenses yields a 29-pixel bar. Unpaid 30 on income 80 spans 50 to 80. |
| [WEB-33](shared/browser/WEB-33-narrow-chart-labels.md) | Confirmed | IncomeChart, IncomeChart | A 12-pixel slot yields ceil(24 / 12) = 2 for label spacing. Narrow fixed mode rotates labels by −40°. |
| [WEB-34](shared/browser/WEB-34-plan-chart-scaling.md) | Updated | niceMax, PlanChart | niceMax rounds the largest absolute plan value up before mirroring. A value of 101 gives a ceiling of 200. |
| [WEB-35](shared/browser/WEB-35-pie-sectors-and-highlight.md) | Confirmed | PieChart, PieChart | Only positive sectors contribute. Three to one gives 270° and 90°, with an extra five pixels for the active radius. |
| [WEB-36](shared/browser/WEB-36-report-change-indicators.md) | Confirmed | Yoy, field | A null trend displays a dash and zero has no direction. The percentage formatter rounds 2.34 to 2.3. |
| [WEB-37](shared/browser/WEB-37-dashboard-zero-states.md) | Confirmed | isZero, ExpectedCashflowWidget | An unpaid amount of 30 keeps a zero-transaction chart visible only in its unpaid variant. |
| [WEB-38](shared/browser/WEB-38-widget-size-selection.md) | Confirmed | sizeOf, defaultSize | Size selection prioritizes width distance, then height and earlier candidates on ties. The large size is available for drafts and unpaid. |
| [WEB-39](shared/browser/WEB-39-two-column-widget-placement.md) | Confirmed | pack, nextCell | Bottoms of five and three place the next two-row card on the right, bringing both to five. |
| [WEB-40](shared/browser/WEB-40-mobile-dashboard-flow.md) | Confirmed | DashboardGrid, DashboardGrid | Below 820 pixels the grid collapses to a column and two 64-pixel rows plus the gap occupy 144 pixels. |
| [WEB-41](shared/browser/WEB-41-dashboard-widget-availability.md) | Confirmed | visibleDashboard, Dashboard | Default empty widgets are filtered before placement. A small latest-invoices card takes three rows. |
| [WEB-42](shared/browser/WEB-42-shortcut-ordering-and-limits.md) | Confirmed | LinkList, LinkList | The link editor limits the list to 20 entries, URL length to 2048 and label length to 80. |
| [WEB-43](shared/browser/WEB-43-balance-and-draft-summaries.md) | Confirmed | balanceCat, DraftsPage | Two overdue records out of five unpaid produce the partial state. The compact draft view uses its first item. |
| [WEB-44](shared/browser/WEB-44-selection-totals.md) | Updated | useBulkSelection, useSelectionAmount | A 150 ms delay and server count guard precede a reference equality check between the saved and current Set. |
| [WEB-45](shared/browser/WEB-45-filter-summaries.md) | Confirmed | listed, counted | Three chosen names display the first plus two. A missing facet count defaults to zero. |
| [WEB-46](shared/browser/WEB-46-pagination-controls.md) | Confirmed | Pagination, Show | Removing previous and next links from the five-entry example leaves three numbered links. |
| [WEB-47](shared/browser/WEB-47-settings-list-paging.md) | Confirmed | SettingsList, SettingsList | With six items per page the eighth index belongs to page index one, covering items seven through ten. |
| [WEB-48](shared/browser/WEB-48-unsaved-navigation-reversal.md) | Confirmed | position, listenForSettingsHistory | Going from history position five to three computes a delta of −2. A blocked move restores +2. |
| [WEB-49](shared/browser/WEB-49-changed-settings-payload.md) | Confirmed | useChangedSettings, useAppearanceForm | Notification groups compare individual values with strict inequality before counting changes. |
| [WEB-50](shared/browser/WEB-50-settings-search-normalization.md) | Confirmed | SettingsDirectory, SettingsDirectory | NFD decomposition removes accents, and punctuation removal yields email from É-mail. Empty groups drop out. |
| [WEB-51](shared/browser/WEB-51-lookup-thresholds-and-delays.md) | Updated | BankSuggestion, PairingCandidates | The main search waits 200 ms after two characters. Duplicate lookup waits 400 ms and checks six characters. Initial bank and pairing queries run immediately. Changes wait 300 and 200 ms respectively. |
| [WEB-52](shared/browser/WEB-52-preview-and-autosave-delays.md) | Confirmed | useDebounced, useLookup | A lookup change at 100 ms moves the 300 ms callback to 400 ms. Autosave waits 1500 ms. |
| [WEB-53](shared/browser/WEB-53-client-countdowns.md) | Confirmed | useCatchUp, save | The password countdown rounds 1501 ms up to two seconds. Download URLs expire after 1000 ms. |
| [WEB-54](shared/browser/WEB-54-file-size-formatting.md) | Confirmed | fileSize, PublicAttachments | The 1024 divisor and whole-kB rounding display 1536 bytes as 2 kB. |
| [WEB-55](shared/browser/WEB-55-attachment-batch-limits.md) | Confirmed | MAX_FILES, AttachmentsField | The count and size predicates allow equality at five files and 25 MiB. |
| [WEB-56](shared/browser/WEB-56-inbox-upload-capacity.md) | Confirmed | Show, InboxAttachDialog | Inbox filtering removes oversized files before applying available slots, keeping the eligible 70 and 80 entries. |
| [WEB-57](shared/browser/WEB-57-import-preview-limits.md) | Confirmed | columnsOf, StatementImport | Zero is a valid mapped column. Preview rows stop at five and the error list stops at fifty. |
| [WEB-58](shared/browser/WEB-58-account-identifiers.md) | Confirmed | Index, Overview | The bank label splits before the slash and then slices the final four digits, yielding 6789. |
| [WEB-59](shared/browser/WEB-59-schedule-groups.md) | Confirmed | Index, isActive | Two true flags and one false produce two active and one inactive. Template and generator totals remain separate. |
| [WEB-60](shared/browser/WEB-60-deal-stage-progress.md) | Confirmed | DealFlowForm, DealFlowForm | At current index one, the previous step is numbered one and the current step two. Completion uses completed_on. |
| [WEB-61](shared/browser/WEB-61-deal-board-movement.md) | Confirmed | Column, Board | The current entry is excluded and scrolling adds the 16-pixel gap to a 240-pixel item. |
| [WEB-62](shared/browser/WEB-62-webhook-event-selection.md) | Confirmed | EventMatrix, WebhookForm | Two selected events out of three give an indeterminate group. Four total minus three active gives one inactive. |
| [WEB-63](shared/browser/WEB-63-consent-permission-totals.md) | Confirmed | MCPConsent, MCPConsent | Offline access does not contribute to the displayed scope counts. The fixture has one write and two reads. |
| [WEB-64](shared/browser/WEB-64-connected-companies.md) | Confirmed | Assistant, ConnectedApps | Rows with the same grant_id share one group and preserve the source member order. |
| [WEB-65](shared/browser/WEB-65-password-character-count.md) | Updated | PasswordInput, Register | The visible password hint counts a😀 as two code points. Native input length counts three UTF-16 units. |
| [WEB-66](shared/browser/WEB-66-port-and-code-constraints.md) | Updated | SmtpForm, REGISTER_MAX_LENGTH | The three-character cap is for reverse charge and supply codes. The branch and activity controls use four and six digits. |
| [WEB-67](shared/browser/WEB-67-name-and-color-limits.md) | Confirmed | Editor, DealFlowForm | Tags cap at 50 characters and company text at 255. A hexadecimal color with its hash has seven characters. |
| [WEB-68](shared/browser/WEB-68-template-token-insertion.md) | Confirmed | Editor | Replacing a selection starting at one with XYZ advances the caret to four. |
| [WEB-69](shared/browser/WEB-69-text-color-on-custom-backgrounds.md) | Confirmed | linearChannel, textOn | Channel conversion branches at 0.04045. Black and white have a luminance contrast ratio of 21. |
| [WEB-70](shared/browser/WEB-70-tag-entry-deduplication.md) | Confirmed | withTyped, TagPicker | Existing-name comparisons ignore case. Within the new list indexOf detects only exact repeated spellings. |
| [WEB-71](shared/browser/WEB-71-contact-initials-and-colors.md) | Confirmed | Initials, Initials | The code units of A, a space and B sum to 163, leaving a remainder of three modulo four. |
| [WEB-72](shared/browser/WEB-72-validation-message-grouping.md) | Confirmed | compile, attributeLabel | Replacement keys prioritize longer literals and a Map deduplicates messages. Line labels increment the index. |
| [WEB-73](shared/browser/WEB-73-navigation-indicators.md) | Confirmed | Navigation, Masthead | The open count caps above 99, the heading threshold is 30 and hint delay is 280 ms. |
| [WEB-74](shared/browser/WEB-74-postal-codes-and-flags.md) | Confirmed | postcodeFormats, flag | Flag conversion adds 0x1F1A5 to each upper-case letter code. The Czech postal formatter groups 123 45. |
| [WEB-75](shared/browser/WEB-75-document-preview-scale.md) | Confirmed | InvoicePreview, InvoicePreview | A 397-pixel preview of a 794-pixel sheet gives 50 percent scale. The zoom adjustment adds 20 points. |
| [WEB-76](shared/browser/WEB-76-printed-title-thresholds.md) | Confirmed | atlas.html, brief.html | At length twelve Atlas crosses its eleven-character threshold while Ledger keeps its original size. The Go length is in bytes. |
| [WEB-77](shared/browser/WEB-77-noir-heading-and-spacing.md) | Confirmed | noir.html, noir.html | The Noir width calculation gives 67 at 938 divided by fourteen and the spacing branch includes three rows. |
| [WEB-78](shared/browser/WEB-78-digest-section-counts.md) | Confirmed | notification-digest.txt | The digest template derives the item count from len of Lines. |
| [WEB-79](shared/browser/WEB-79-localized-landing-examples.md) | Confirmed | sampleFormat, Case | The Czech illustration uses 25 per euro and converts 2400 to five digits representing 60000. |
| [WEB-80](shared/browser/WEB-80-receipt-animation-timing.md) | Confirmed | Case, Press | The index-three delay is 180 ms and the angle is 49.08°. Pointer displacement divides by clientWidth before scaling. |
| [WEB-81](shared/browser/WEB-81-ribbon-spacing-and-motion.md) | Confirmed | minimumGap, Ribbon | The path samples both endpoints of 64 intervals. A 90-pixel reduction on a 300-pixel span leaves scale 0.7. |
| [WEB-82](shared/browser/WEB-82-wordmark-clipping-and-pause.md) | Confirmed | dot, Word | Eight paths use opposing halves and a 40-pixel deduction leaves 25 on a 65-pixel cut position. |
| [WEB-83](shared/browser/WEB-83-client-identifiers-and-qr-freshness.md) | Confirmed | randomUUID, useQrSvg | The UUID fallback formats sixteen bytes as 32 hexadecimal digits plus four separators. Stale QR results are ignored. |
| [WEB-84](shared/browser/WEB-84-automatic-rate-date.md) | Confirmed | emptyRate, useExchangeRate | The empty-rate pattern permits automatic quotes. A manual entry takes priority over date-driven updates. |
| [WEB-85](shared/browser/WEB-85-signed-movement-styling.md) | Confirmed | MovementTable, TodoText | A minus prefix selects the negative branch even for the text −0. |
| [WEB-86](shared/browser/WEB-86-additional-records-and-billing-warnings.md) | Confirmed | SubjectInvoiceSectionList, SubjectExpenseSectionList | Twelve entries exceed the six visible slots. Extra items are counted separately from alternating colors. |
| [WEB-87](shared/browser/WEB-87-advance-labels-and-settlement-data.md) | Updated | advanceLabel, toInvoiceInput | An advance with no VAT rows uses the proforma branch. The settlement boolean independently gates tax_document_ids. |
| [WEB-88](shared/browser/WEB-88-menu-request-ordering.md) | Confirmed | SettingsLayout, SettingsLayout | A response tagged four cannot overwrite the result once the request counter reaches five. |
| [WEB-89](shared/browser/WEB-89-dashboard-editor-slot-numbering-and-limits.md) | Confirmed | slotsOf, LayoutEditor | The key seed starts at the larger of six and four. The next key is seven even after a deletion. |
| [WEB-90](shared/browser/WEB-90-dashboard-layout-equivalence.md) | Updated | LayoutEditor, widgetValue | Serialized link and cell values matching the default select the deletion path on save. |
| [WEB-91](shared/browser/WEB-91-foreign-price-fallback-in-the-inventory-picker.md) | Confirmed | InventorySuggestionsOf, InventoryPicker | With no matching alternate price the primary 200 is formatted in USD without conversion or a currency guard. |
