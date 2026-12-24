# Reports, dashboard, contacts, deals and inventory

All rows were reviewed against code. Test links point to examples. See the [map](README.md) for execution results and the [Czech VAT review](cz-vat.md) for legal comparisons.

Amounts use the company’s local currency. [Money.Round](../../support/tax/decimal/decimal.go#L30) uses currency precision or two decimals without a currency. [Proportion](../../support/tax/decimal/proportion.go#L15) rounds the source amount and result to two decimals and returns zero for a zero denominator. [Live documents](../../actions/live_documents.go#L4) exclude drafts and deleted records. Dates are inclusive unless stated otherwise.

## Ledger entries and VAT

| ID | Calculation | Status |
|---|---|---|
| [REP-01](shared/reports/REP-01-report-date-and-vat-basis.md) | Report date and VAT basis | Product |
| [REP-02](shared/reports/REP-02-invoiced-income.md) | Invoiced income | Product |
| [REP-03](shared/reports/REP-03-reportable-expenses.md) | Reportable expenses | Verified |
| [REP-04](shared/reports/REP-04-expenses-after-deductible-vat.md) | Expenses after deductible VAT | Verified |
| [REP-05](shared/reports/REP-05-cash-receipts-and-payments.md) | Cash receipts and payments | Verified |
| [REP-06](shared/reports/REP-06-vat-allocated-to-partial-payments.md) | VAT allocated to partial payments | Product |
| [REP-07](shared/reports/REP-07-linked-payment-tax-source.md) | Linked payment tax source | Verified |
| [REP-08](shared/reports/REP-08-paid-cost-after-partial-vat-deduction.md) | Paid cost after partial VAT deduction | Verified |

Test examples cover [payment currencies](../../tests/feature/reports_test.go#L80), [ordering](../../tests/feature/reports_test.go#L505), [year boundaries](../../tests/feature/reports_test.go#L557) and [advances](../../tests/feature/reports_test.go#L582).

## Periods, tags and goals

| ID | Calculation | Status |
|---|---|---|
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

Test examples cover [year-on-year comparisons](../../tests/feature/reports_test.go#L212), [goals](../../tests/feature/reports_test.go#L351) and [MCP](../../tests/feature/mcp_reports_test.go#L11).

See [Czech registration turnover](cz-vat.md) for REP-20 through REP-22.

## Dashboard

| ID | Calculation | Status |
|---|---|---|
| [REP-23](shared/reports/REP-23-dashboard-period-and-unpaid-values.md) | Dashboard period and unpaid values | Product |
| [REP-64](shared/reports/REP-64-unpaid-invoice-net-amount.md) | Unpaid invoice net amount | Product |
| [REP-65](shared/reports/REP-65-dashboard-period-keys.md) | Dashboard period keys | Product |
| [REP-66](shared/reports/REP-66-cash-flow-forecast-intervals.md) | Cash flow forecast intervals | Product |
| [REP-24](shared/reports/REP-24-unpaid-and-overdue-cards.md) | Unpaid and overdue cards | Product |
| [REP-25](shared/reports/REP-25-account-balance-and-freshness.md) | Account balance and freshness | Product |
| [REP-26](shared/reports/REP-26-thirty-day-cash-flow-forecast.md) | Thirty-day cash-flow forecast | Product |
| [REP-27](shared/reports/REP-27-scheduled-cash-flow-dates.md) | Scheduled cash-flow dates | Product |
| [REP-28](shared/reports/REP-28-recurring-plan-totals.md) | Recurring plan totals | Product |

Test examples cover [unpaid documents](../../tests/feature/dashboard_test.go#L75), [bank balances](../../tests/feature/dashboard_test.go#L121) and [forecasting](../../tests/feature/dashboard_test.go#L189). The [tax card](../../actions/dashboard.go#L512) calls the shared estimate for this year and hides unsupported countries and years.

## Rankings and contacts

| ID | Calculation | Status |
|---|---|---|
| [REP-29](shared/reports/REP-29-contact-ranking-order.md) | Contact ranking order | Product |
| [REP-30](shared/reports/REP-30-customer-revenue-ranking.md) | Customer revenue ranking | Product |
| [REP-31](shared/reports/REP-31-net-debtor-ranking.md) | Net debtor ranking | Product |
| [REP-32](shared/reports/REP-32-supplier-and-creditor-rankings.md) | Supplier and creditor rankings | Product |
| [REP-33](shared/reports/REP-33-contact-revenue-and-spending-history.md) | Contact revenue and spending history | Product |
| [REP-34](shared/reports/REP-34-average-payment-delay.md) | Average payment delay | Product |
| [REP-35](shared/reports/REP-35-contacts-overdue-for-a-new-invoice.md) | Contacts overdue for a new invoice | Product |
| [REP-36](shared/reports/REP-36-contact-section-totals.md) | Contact section totals | Product |

Test examples cover [rankings](../../tests/feature/reports_test.go#L324) and [contacts](../../tests/feature/contact_overview_test.go#L40).

## Lists and deals

| ID | Calculation | Status |
|---|---|---|
| [REP-37](shared/reports/REP-37-invoice-tab-counters.md) | Invoice tab counters | Product |
| [REP-38](shared/reports/REP-38-estimate-and-expense-tabs.md) | Estimate and expense tabs | Product |
| [REP-39](shared/reports/REP-39-bulk-selection-total.md) | Bulk selection total | Product |
| [REP-40](shared/reports/REP-40-deal-currency-conversion.md) | Deal currency conversion | Product |
| [REP-41](shared/reports/REP-41-pipeline-stage-value.md) | Pipeline stage value | Product |

Test examples cover [correction summaries](../../tests/feature/correction_summary_test.go) and [deals](../../tests/feature/deals_test.go#L156).

## Inventory

| ID | Calculation | Status |
|---|---|---|
| [REP-42](shared/inventory/REP-42-stock-level-and-recent-movement.md) | Stock level and recent movement | Product |
| [REP-43](shared/inventory/REP-43-negative-stock-guard.md) | Negative stock guard | Product |
| [REP-44](shared/inventory/REP-44-dated-stocktake-and-import-adjustments.md) | Dated stocktake and import adjustments | Product |
| [REP-45](shared/inventory/REP-45-manual-inventory-movement.md) | Manual inventory movement | Product |
| [REP-46](shared/inventory/REP-46-stock-changes-from-documents.md) | Stock changes from documents | Product |
| [REP-47](shared/inventory/REP-47-moving-average-acquisition-cost.md) | Moving average acquisition cost | Verified |
| [REP-48](shared/inventory/REP-48-stock-valuation-after-issues.md) | Stock valuation after issues | Verified |
| [REP-49](shared/inventory/REP-49-unit-margin-and-percentage.md) | Unit margin and percentage | Product |
| [REP-50](shared/inventory/REP-50-monthly-movement-margin.md) | Monthly movement margin | Product |

Test examples cover [average cost](../../tests/feature/inventory_test.go#L159), [negative stock](../../tests/feature/inventory_test.go#L211), [foreign prices](../../tests/feature/inventory_test.go#L567) and [margin](../../tests/feature/inventory_test.go#L630).

## Additional rules from the coverage review

| ID | Calculation | Status |
|---|---|---|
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

## Contact and ledger queries

| ID | Calculation | Status |
|---|---|---|
| [SQL-101](shared/reports/SQL-101-contact-estimate-counts.md) | Contact estimate counts and preview limits | Product |
| [SQL-102](shared/reports/SQL-102-ledger-calendar-grouping.md) | Ledger grouping by calendar date | Product |

## Expression review, 24 December 2026

| ID | Calculation | Status |
|---|---|---|
| [REP-67](shared/reports/REP-67-current-report-period-number.md) | Current report period number | Product |
| [SQL-104](shared/reports/SQL-104-paid-business-cost.md) | Paid business cost | Product |
