# Calculation review history

[Register](README.md) · [How to record a change](../../CONTRIBUTING.md#calculation-changes)

The country reviews and the [23 December 2026 audit](audit.md) document the baseline at `c569ad6`. Append dated results here when implementations change. Keep earlier decisions and explain the evidence or remaining uncertainty.

## Baseline decisions for the affected rules

These are the results from the 23 December audit for the rules touched the next day. Follow the worked example for the calculation and the legal basis on the same page for the full list of sources.

| ID | Date | Result | Evidence |
|---|---|---|---|
| ACT-39 | 2026-12-23 | product | [Report and export year choices](shared/actions/ACT-39-report-and-export-year-choices.md#expected-calculation-and-worked-example) |
| DOC-01 | 2026-12-23 | product | [Currency precision limits](shared/documents/DOC-01-currency-precision-limits.md#expected-calculation-and-worked-example) |
| DOC-09 | 2026-12-23 | mismatch | [Document exchange rate](shared/documents/DOC-09-document-exchange-rate.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p4) |
| DOC-10 | 2026-12-23 | product | [Billable and free lines](shared/documents/DOC-10-billable-and-free-lines.md#expected-calculation-and-worked-example) |
| DOC-13 | 2026-12-23 | verified | [Tax-exclusive line totals](shared/documents/DOC-13-tax-exclusive-line-totals.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p36) |
| DOC-14 | 2026-12-23 | verified | [Tax-inclusive line bases](shared/documents/DOC-14-tax-inclusive-line-bases.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p37) |
| DOC-15 | 2026-12-23 | verified | [VAT groups and invoice totals](shared/documents/DOC-15-vat-groups-and-invoice-totals.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p37) |
| DOC-16 | 2026-12-23 | verified | [Whole-unit rounding after advances](shared/documents/DOC-16-whole-unit-rounding-after-advances.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p36) |
| DOC-17 | 2026-12-23 | verified | [Self-assessed expense VAT](shared/documents/DOC-17-self-assessed-expense-vat.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p92a) |
| DOC-19 | 2026-12-23 | mismatch | [Local currency totals](shared/documents/DOC-19-local-currency-totals.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p4) |
| DOC-23 | 2026-12-23 | mismatch | [Payment split across VAT rates](shared/payments/DOC-23-payment-split-across-vat-rates.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p20a) |
| DOC-26 | 2026-12-23 | mismatch | [VAT balance after advances](shared/payments/DOC-26-vat-balance-after-advances.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p37a) |
| DOC-27 | 2026-12-23 | mismatch | [Local settlement by VAT group](shared/payments/DOC-27-local-settlement-by-vat-group.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p37a) |
| DOC-31 | 2026-12-23 | product | [Payment matching tolerance](shared/payments/DOC-31-payment-matching-tolerance.md#expected-calculation-and-worked-example) |
| DOC-37 | 2026-12-23 | mismatch | [Payment completion date](shared/payments/DOC-37-payment-completion-date.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2012-89#p1957) |
| REP-01 | 2026-12-23 | product | [Report date and VAT basis](shared/reports/REP-01-report-date-and-vat-basis.md#expected-calculation-and-worked-example) |
| REP-02 | 2026-12-23 | product | [Invoiced income](shared/reports/REP-02-invoiced-income.md#expected-calculation-and-worked-example) |
| REP-03 | 2026-12-23 | mismatch | [Reportable expenses](shared/reports/REP-03-reportable-expenses.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p7b) |
| REP-04 | 2026-12-23 | mismatch | [Expenses after deductible VAT](shared/reports/REP-04-expenses-after-deductible-vat.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p75) |
| REP-05 | 2026-12-23 | mismatch | [Cash receipts and payments](shared/reports/REP-05-cash-receipts-and-payments.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p38) |
| REP-06 | 2026-12-23 | product | [VAT allocated to partial payments](shared/reports/REP-06-vat-allocated-to-partial-payments.md#expected-calculation-and-worked-example) |
| REP-07 | 2026-12-23 | mismatch | [Linked payment tax source](shared/reports/REP-07-linked-payment-tax-source.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p20a) |
| REP-08 | 2026-12-23 | mismatch | [Paid cost after partial VAT deduction](shared/reports/REP-08-paid-cost-after-partial-vat-deduction.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p73) |
| REP-10 | 2026-12-23 | product | [Rounded report rows and totals](shared/reports/REP-10-rounded-report-rows-and-totals.md#expected-calculation-and-worked-example) |
| REP-11 | 2026-12-23 | product | [Year-over-year change](shared/reports/REP-11-year-over-year-change.md#expected-calculation-and-worked-example) |
| REP-12 | 2026-12-23 | product | [Five-year period detail](shared/reports/REP-12-five-year-period-detail.md#expected-calculation-and-worked-example) |
| REP-13 | 2026-12-23 | product | [Primary report tag](shared/reports/REP-13-primary-report-tag.md#expected-calculation-and-worked-example) |
| REP-14 | 2026-12-23 | product | [Positive tag shares](shared/reports/REP-14-positive-tag-shares.md#expected-calculation-and-worked-example) |
| REP-15 | 2026-12-23 | product | [Tagged document totals](shared/reports/REP-15-tagged-document-totals.md#expected-calculation-and-worked-example) |
| REP-16 | 2026-12-23 | product | [Suggested monthly plan](shared/reports/REP-16-suggested-monthly-plan.md#expected-calculation-and-worked-example) |
| REP-17 | 2026-12-23 | product | [Planned and actual profit](shared/reports/REP-17-planned-and-actual-profit.md#expected-calculation-and-worked-example) |
| REP-18 | 2026-12-23 | product | [Goal difference and fulfilment](shared/reports/REP-18-goal-difference-and-fulfilment.md#expected-calculation-and-worked-example) |
| REP-20 | 2026-12-23 | mismatch | [Annual VAT turnover source](countries/cz/vat/REP-20-annual-vat-turnover-source.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| REP-21 | 2026-12-23 | mismatch | [Turnover after reverse charge](countries/cz/vat/REP-21-turnover-after-reverse-charge.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| REP-22 | 2026-12-23 | mismatch | [Turnover limit progress](countries/cz/vat/REP-22-turnover-limit-progress.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| REP-23 | 2026-12-23 | product | [Dashboard period and unpaid values](shared/reports/REP-23-dashboard-period-and-unpaid-values.md#expected-calculation-and-worked-example) |
| REP-24 | 2026-12-23 | product | [Unpaid and overdue cards](shared/reports/REP-24-unpaid-and-overdue-cards.md#expected-calculation-and-worked-example) |
| REP-26 | 2026-12-23 | product | [Thirty-day cash-flow forecast](shared/reports/REP-26-thirty-day-cash-flow-forecast.md#expected-calculation-and-worked-example) |
| REP-29 | 2026-12-23 | product | [Contact ranking order](shared/reports/REP-29-contact-ranking-order.md#expected-calculation-and-worked-example) |
| REP-30 | 2026-12-23 | product | [Customer revenue ranking](shared/reports/REP-30-customer-revenue-ranking.md#expected-calculation-and-worked-example) |
| REP-32 | 2026-12-23 | product | [Supplier and creditor rankings](shared/reports/REP-32-supplier-and-creditor-rankings.md#expected-calculation-and-worked-example) |
| REP-40 | 2026-12-23 | product | [Deal currency conversion](shared/reports/REP-40-deal-currency-conversion.md#expected-calculation-and-worked-example) |
| REP-47 | 2026-12-23 | mismatch | [Moving average acquisition cost](shared/inventory/REP-47-moving-average-acquisition-cost.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/1991-563#p25) |
| REP-48 | 2026-12-23 | mismatch | [Stock valuation after issues](shared/inventory/REP-48-stock-valuation-after-issues.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/1991-563#p25) |
| REP-49 | 2026-12-23 | product | [Unit margin and percentage](shared/inventory/REP-49-unit-margin-and-percentage.md#expected-calculation-and-worked-example) |
| REP-50 | 2026-12-23 | product | [Monthly movement margin](shared/inventory/REP-50-monthly-movement-margin.md#expected-calculation-and-worked-example) |
| REP-61 | 2026-12-23 | product | [Monthly stock movement grouping](shared/inventory/REP-61-monthly-stock-movement-grouping.md#expected-calculation-and-worked-example) |
| REP-62 | 2026-12-23 | product | [Monthly goal storage and precision](shared/reports/REP-62-monthly-goal-storage-and-precision.md#expected-calculation-and-worked-example) |
| SUP-03 | 2026-12-23 | product | [Pricing regime fallback](shared/services/SUP-03-pricing-regime-fallback.md#expected-calculation-and-worked-example) |
| SUP-04 | 2026-12-23 | product | [Document unit lookup](shared/services/SUP-04-document-unit-lookup.md#expected-calculation-and-worked-example) |
| SUP-32 | 2026-12-23 | product | [Current and annual estimate inputs](countries/cz/income-tax/SUP-32-current-and-annual-estimate-inputs.md#expected-calculation-and-worked-example) |
| SUP-33 | 2026-12-23 | product | [Signed deduction inputs](countries/cz/income-tax/SUP-33-signed-deduction-inputs.md#expected-calculation-and-worked-example) |
| SUP-34 | 2026-12-23 | verified | [Percentage expense caps](countries/cz/income-tax/SUP-34-percentage-expense-caps.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p7) |
| SUP-35 | 2026-12-23 | verified | [Flat-tax band amounts](countries/cz/income-tax/SUP-35-flat-tax-band-amounts.md#expected-calculation-and-worked-example) · [Source](https://financnisprava.gov.cz/cs/dane/dane/dan-z-prijmu/pausalni-dan/informace-k-institutu-pausalni-dane-pro-rok) |
| SUP-36 | 2026-12-23 | verified | [Social advance prefill periods](countries/cz/income-tax/SUP-36-social-advance-prefill-periods.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/1992-589#p14) |
| SUP-38 | 2026-12-23 | mismatch | [EU VAT grouping key](countries/cz/vat/SUP-38-eu-vat-grouping-key.md#expected-calculation-and-worked-example) · [Source](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHSHV) |
| SUP-39 | 2026-12-23 | mismatch | [Proportional purchase reporting](countries/cz/vat/SUP-39-proportional-purchase-reporting.md#expected-calculation-and-worked-example) · [Source](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHKH1) |
| SUP-40 | 2026-12-23 | mismatch | [EPO return presence flags](countries/cz/vat/SUP-40-epo-return-presence-flags.md#expected-calculation-and-worked-example) · [Source](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3) |
| SUP-41 | 2026-12-23 | mismatch | [EPO filer field limits](countries/cz/vat/SUP-41-epo-filer-field-limits.md#expected-calculation-and-worked-example) · [Source](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3) |
| SUP-52 | 2026-12-23 | product | [Report query windows](shared/services/SUP-52-report-query-windows.md#expected-calculation-and-worked-example) |
| SUP-53 | 2026-12-23 | product | [Adjacent payment aggregation](shared/services/SUP-53-adjacent-payment-aggregation.md#expected-calculation-and-worked-example) |
| SUP-54 | 2026-12-23 | product | [Tag and document order](shared/services/SUP-54-tag-and-document-order.md#expected-calculation-and-worked-example) |
| SUP-55 | 2026-12-23 | product | [Ranking ties and limits](shared/services/SUP-55-ranking-ties-and-limits.md#expected-calculation-and-worked-example) |
| SUP-56 | 2026-12-23 | product | [Missing versus zero plan adjustment](shared/services/SUP-56-missing-versus-zero-plan-adjustment.md#expected-calculation-and-worked-example) |
| SUP-57 | 2026-12-23 | product | [Cash flow interval rounding](shared/services/SUP-57-cash-flow-interval-rounding.md#expected-calculation-and-worked-example) |
| SUP-58 | 2026-12-23 | product | [Inventory period filters](shared/services/SUP-58-inventory-period-filters.md#expected-calculation-and-worked-example) |
| TAX-01 | 2026-12-23 | product | [Income tax estimate period](countries/cz/income-tax/TAX-01-income-tax-estimate-period.md#expected-calculation-and-worked-example) |
| TAX-02 | 2026-12-23 | mismatch | [Income and expense recognition](countries/cz/income-tax/TAX-02-income-and-expense-recognition.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p23) |
| TAX-03 | 2026-12-23 | mismatch | [Percentage expense allowance](countries/cz/income-tax/TAX-03-percentage-expense-allowance.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p7) |
| TAX-05 | 2026-12-23 | mismatch | [Gift deduction threshold](countries/cz/income-tax/TAX-05-gift-deduction-threshold.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p15) |
| TAX-06 | 2026-12-23 | mismatch | [Housing loan interest](countries/cz/income-tax/TAX-06-housing-loan-interest.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p15) |
| TAX-07 | 2026-12-23 | verified | [Retirement and care deductions](countries/cz/income-tax/TAX-07-retirement-and-care-deductions.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p15) |
| TAX-08 | 2026-12-23 | verified | [Taxable base rounding](countries/cz/income-tax/TAX-08-taxable-base-rounding.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p16) |
| TAX-09 | 2026-12-23 | verified | [Progressive personal income tax](countries/cz/income-tax/TAX-09-progressive-personal-income-tax.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p16) |
| TAX-10 | 2026-12-23 | mismatch | [Personal, spouse and EET credits](countries/cz/income-tax/TAX-10-personal-and-spouse-credits.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p35ba) |
| TAX-11 | 2026-12-23 | mismatch | [Child credits and bonus](countries/cz/income-tax/TAX-11-child-credits-and-bonus.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p35c) |
| TAX-12 | 2026-12-23 | verified | [Minimum insurance advances](countries/cz/income-tax/TAX-12-minimum-insurance-advances.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/1992-589#p14) |
| TAX-13 | 2026-12-23 | verified | [Social advance schedule](countries/cz/income-tax/TAX-13-social-advance-schedule.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/1992-589#p14) |
| TAX-14 | 2026-12-23 | mismatch | [Insurance month counts](countries/cz/income-tax/TAX-14-insurance-month-counts.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/1995-155#p10) |
| TAX-15 | 2026-12-23 | verified | [Secondary activity participation](countries/cz/income-tax/TAX-15-secondary-activity-participation.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/1995-155#p10) |
| TAX-16 | 2026-12-23 | mismatch | [Social insurance contribution](countries/cz/income-tax/TAX-16-social-insurance-contribution.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/1992-589#p5b) |
| TAX-17 | 2026-12-23 | verified | [Health insurance contribution](countries/cz/income-tax/TAX-17-health-insurance-contribution.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/1992-592#p2) |
| TAX-18 | 2026-12-23 | mismatch | [Flat-tax installments](countries/cz/income-tax/TAX-18-flat-tax-installments.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p38lk) |
| TAX-19 | 2026-12-23 | verified | [EET OFF surcharge](countries/cz/income-tax/TAX-19-eet-off-surcharge.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/1992-586/zneni-20270101#p38lk) |
| TAX-21 | 2026-12-23 | product | [Advances paid to date](countries/cz/income-tax/TAX-21-advances-paid-to-date.md#expected-calculation-and-worked-example) |
| TAX-22 | 2026-12-23 | product | [Current balance and annual shortfall](countries/cz/income-tax/TAX-22-current-balance-and-annual-shortfall.md#expected-calculation-and-worked-example) |
| TAX-23 | 2026-12-23 | mismatch | [VAT filing document selection](countries/cz/vat/TAX-23-vat-filing-document-selection.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-24 | 2026-12-23 | mismatch | [Monthly and quarterly VAT periods](countries/cz/vat/TAX-24-monthly-and-quarterly-vat-periods.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-25 | 2026-12-23 | mismatch | [VAT partner region](countries/cz/vat/TAX-25-vat-partner-region.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-26 | 2026-12-23 | verified | [VAT rate bands](countries/cz/vat/TAX-26-vat-rate-bands.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-28 | 2026-12-23 | mismatch | [Partial VAT deduction](countries/cz/vat/TAX-28-partial-vat-deduction.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-29 | 2026-12-23 | mismatch | [Ordinary VAT sales](countries/cz/vat/TAX-29-ordinary-vat-sales.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-30 | 2026-12-23 | mismatch | [Reverse-charge sales](countries/cz/vat/TAX-30-reverse-charge-sales.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-31 | 2026-12-23 | mismatch | [Reverse-charge purchases](countries/cz/vat/TAX-31-reverse-charge-purchases.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-32 | 2026-12-23 | mismatch | [Input VAT return lines](countries/cz/vat/TAX-32-input-vat-return-lines.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-33 | 2026-12-23 | mismatch | [VAT return line rounding](countries/cz/vat/TAX-33-vat-return-line-rounding.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-34 | 2026-12-23 | mismatch | [VAT payable or refundable](countries/cz/vat/TAX-34-vat-payable-or-refundable.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-35 | 2026-12-23 | verified | [Control statement detail threshold](countries/cz/vat/TAX-35-control-statement-detail-threshold.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-36 | 2026-12-23 | mismatch | [Reverse-charge control statement](countries/cz/vat/TAX-36-reverse-charge-control-statement.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-37 | 2026-12-23 | mismatch | [EU recapitulative statement](countries/cz/vat/TAX-37-eu-recapitulative-statement.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-44 | 2026-12-23 | verified | [ISDOC advance allocation](countries/cz/isdoc/TAX-44-isdoc-advance-allocation.md#expected-calculation-and-worked-example) · [Source](https://isdoc.cz/6.0.2/doc/isdoc.html) |
| TAX-56 | 2026-12-23 | mismatch | [EPO monetary field formatting](countries/cz/vat/TAX-56-epo-monetary-field-formatting.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-66 | 2026-12-23 | product | [Annual secondary activity indicator](countries/cz/income-tax/TAX-66-annual-secondary-activity-indicator.md#expected-calculation-and-worked-example) |
| TAX-68 | 2026-12-23 | verified | [EPO date formatting](countries/cz/vat/TAX-68-epo-date-formatting.md#expected-calculation-and-worked-example) · [Source](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3) |
| TAX-69 | 2026-12-23 | mismatch | [EPO address fields](countries/cz/vat/TAX-69-epo-address-fields.md#expected-calculation-and-worked-example) · [Source](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3) |
| ACT-19 | 2026-12-23 | product | [Ledger movement amount](shared/actions/ACT-19-ledger-movement-amount.md#expected-calculation-and-worked-example) |
| ACT-25 | 2026-12-23 | verified | [Spouse deduction months](countries/cz/income-tax/ACT-25-spouse-deduction-months.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p35ba) |
| DATE-03 | 2026-12-23 | product | [Invoice due and overdue days](shared/schedules/DATE-03-invoice-due-and-overdue-days.md#expected-calculation-and-worked-example) |
| DOC-29 | 2026-12-23 | product | [Bank movement amount](shared/payments/DOC-29-bank-movement-amount.md#expected-calculation-and-worked-example) |
| DOC-32 | 2026-12-23 | product | [Booked payment total](shared/payments/DOC-32-booked-payment-total.md#expected-calculation-and-worked-example) |
| DOC-36 | 2026-12-23 | product | [Paid status determination](shared/payments/DOC-36-paid-status-determination.md#expected-calculation-and-worked-example) |
| DOC-44 | 2026-12-23 | product | [Payment removal and remaining coverage](shared/payments/DOC-44-payment-removal-and-remaining-coverage.md#expected-calculation-and-worked-example) |
| DOC-45 | 2026-12-23 | product | [Clearing all booked payments](shared/payments/DOC-45-clearing-all-booked-payments.md#expected-calculation-and-worked-example) |
| DOC-53 | 2026-12-23 | product | [Tax document settlement count](shared/payments/DOC-53-tax-document-settlement-count.md#expected-calculation-and-worked-example) |
| MOD-12 | 2026-12-23 | product | [Invoice payment and due flags](shared/models/MOD-12-invoice-payment-and-due-flags.md#expected-calculation-and-worked-example) |
| MOD-13 | 2026-12-23 | product | [Invoice tab membership](shared/models/MOD-13-invoice-tab-membership.md#expected-calculation-and-worked-example) |
| MOD-14 | 2026-12-23 | product | [Expense overdue state](shared/models/MOD-14-expense-overdue-state.md#expected-calculation-and-worked-example) |
| MOD-15 | 2026-12-23 | product | [Expense month window](shared/models/MOD-15-expense-month-window.md#expected-calculation-and-worked-example) |
| MOD-22 | 2026-12-23 | verified | [Czech expense percentage choices](countries/cz/income-tax/MOD-22-czech-expense-percentage-choices.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p7) |
| REP-19 | 2026-12-23 | product | [MCP report totals](shared/reports/REP-19-mcp-report-totals.md#expected-calculation-and-worked-example) |
| REP-25 | 2026-12-23 | product | [Account balance and freshness](shared/reports/REP-25-account-balance-and-freshness.md#expected-calculation-and-worked-example) |
| REP-27 | 2026-12-23 | product | [Scheduled cash-flow dates](shared/reports/REP-27-scheduled-cash-flow-dates.md#expected-calculation-and-worked-example) |
| REP-31 | 2026-12-23 | product | [Net debtor ranking](shared/reports/REP-31-net-debtor-ranking.md#expected-calculation-and-worked-example) |
| REP-63 | 2026-12-23 | product | [MCP report period validation](shared/reports/REP-63-mcp-report-period-validation.md#expected-calculation-and-worked-example) |
| TAX-04 | 2026-12-23 | product | [Saved deduction amounts](countries/cz/income-tax/TAX-04-saved-deduction-amounts.md#expected-calculation-and-worked-example) |
| TAX-20 | 2026-12-23 | mismatch | [Income tax advance entry](countries/cz/income-tax/TAX-20-income-tax-advance-entry.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p38a) |
| ACT-66 | 2026-12-23 | product | [MCP deal amount and rate precision](shared/actions/ACT-66-mcp-deal-amount-and-rate-precision.md#expected-calculation-and-worked-example) |
| DOC-02 | 2026-12-23 | product | [Percentage point conversion](shared/documents/DOC-02-percentage-point-conversion.md#expected-calculation-and-worked-example) |
| DOC-18 | 2026-12-23 | verified | [Discount by VAT rate](shared/documents/DOC-18-discount-by-vat-rate.md#expected-calculation-and-worked-example) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p36) |

## Financial calculation refactor · 24 December 2026

The rows below record a source move or direct test review against `c569ad6`. The inputs, formula, order of operations and rounding remain unchanged. The linked pages retain the legal findings from the baseline. In particular, REP-08 still rounds each payment independently. The new signed-share test preserves that behavior for refunds too.

| ID | Date | Result | Evidence |
|---|---|---|---|
| ACT-39 | 2026-12-24 | unchanged | [Report and export year choices](shared/actions/ACT-39-report-and-export-year-choices.md) — `reports.go`. |
| DOC-01 | 2026-12-24 | unchanged | [Currency precision limits](shared/documents/DOC-01-currency-precision-limits.md) — `totals.go`. |
| DOC-09 | 2026-12-24 | unchanged | [Document exchange rate](shared/documents/DOC-09-document-exchange-rate.md) — `calculate.go`, `faults.go`. |
| DOC-10 | 2026-12-24 | unchanged | [Billable and free lines](shared/documents/DOC-10-billable-and-free-lines.md) — `calculate.go`. |
| DOC-13 | 2026-12-24 | unchanged | [Tax-exclusive line totals](shared/documents/DOC-13-tax-exclusive-line-totals.md) — `lines.go`. |
| DOC-14 | 2026-12-24 | unchanged | [Tax-inclusive line bases](shared/documents/DOC-14-tax-inclusive-line-bases.md) — `lines.go`. |
| DOC-15 | 2026-12-24 | unchanged | [VAT groups and invoice totals](shared/documents/DOC-15-vat-groups-and-invoice-totals.md) — `totals.go`, `documents.go`. |
| DOC-16 | 2026-12-24 | unchanged | [Whole-unit rounding after advances](shared/documents/DOC-16-whole-unit-rounding-after-advances.md) — `documents.go`. |
| DOC-17 | 2026-12-24 | unchanged | [Self-assessed expense VAT](shared/documents/DOC-17-self-assessed-expense-vat.md) — `totals.go`. |
| DOC-19 | 2026-12-24 | unchanged | [Local currency totals](shared/documents/DOC-19-local-currency-totals.md) — `totals.go`, `currency.go`. |
| DOC-23 | 2026-12-24 | unchanged | [Payment split across VAT rates](shared/payments/DOC-23-payment-split-across-vat-rates.md) — references to `documents_test.go`. |
| DOC-26 | 2026-12-24 | unchanged | [VAT balance after advances](shared/payments/DOC-26-vat-balance-after-advances.md) — references to `documents_test.go`. |
| DOC-27 | 2026-12-24 | unchanged | [Local settlement by VAT group](shared/payments/DOC-27-local-settlement-by-vat-group.md) — `advances.go`. |
| DOC-31 | 2026-12-24 | unchanged | [Payment matching tolerance](shared/payments/DOC-31-payment-matching-tolerance.md) — references to `documents_test.go`. |
| DOC-37 | 2026-12-24 | unchanged | [Payment completion date](shared/payments/DOC-37-payment-completion-date.md) — references to `documents_test.go`. |
| REP-01 | 2026-12-24 | unchanged | [Report date and VAT basis](shared/reports/REP-01-report-date-and-vat-basis.md) — `report_ledger.go`, `reports.go`. |
| REP-02 | 2026-12-24 | unchanged | [Invoiced income](shared/reports/REP-02-invoiced-income.md) — `report_ledger.go`. |
| REP-03 | 2026-12-24 | unchanged | [Reportable expenses](shared/reports/REP-03-reportable-expenses.md) — `report_ledger.go`. |
| REP-04 | 2026-12-24 | unchanged | [Expenses after deductible VAT](shared/reports/REP-04-expenses-after-deductible-vat.md) — `report_ledger.go`. |
| REP-05 | 2026-12-24 | unchanged | [Cash receipts and payments](shared/reports/REP-05-cash-receipts-and-payments.md) — `report_payments.go`. |
| REP-06 | 2026-12-24 | unchanged | [VAT allocated to partial payments](shared/reports/REP-06-vat-allocated-to-partial-payments.md) — references to `payments_test.go`. |
| REP-07 | 2026-12-24 | unchanged | [Linked payment tax source](shared/reports/REP-07-linked-payment-tax-source.md) — `report_payments.go`. |
| REP-08 | 2026-12-24 | unchanged | [Paid cost after partial VAT deduction](shared/reports/REP-08-paid-cost-after-partial-vat-deduction.md) — `report_payments.go`, `self_assessed_cost.go`. |
| REP-10 | 2026-12-24 | unchanged | [Rounded report rows and totals](shared/reports/REP-10-rounded-report-rows-and-totals.md) — `reports.go`, `year.go`. |
| REP-11 | 2026-12-24 | unchanged | [Year-over-year change](shared/reports/REP-11-year-over-year-change.md) — references to `year_test.go`. |
| REP-12 | 2026-12-24 | unchanged | [Five-year period detail](shared/reports/REP-12-five-year-period-detail.md) — `period_report.go`. |
| REP-13 | 2026-12-24 | unchanged | [Primary report tag](shared/reports/REP-13-primary-report-tag.md) — `report_ledger.go`. |
| REP-14 | 2026-12-24 | unchanged | [Positive tag shares](shared/reports/REP-14-positive-tag-shares.md) — `tag_shares.go`. |
| REP-15 | 2026-12-24 | unchanged | [Tagged document totals](shared/reports/REP-15-tagged-document-totals.md) — `tag_year.go`. |
| REP-16 | 2026-12-24 | unchanged | [Suggested monthly plan](shared/reports/REP-16-suggested-monthly-plan.md) — `report_goals.go`, `monthly.go`. |
| REP-17 | 2026-12-24 | unchanged | [Planned and actual profit](shared/reports/REP-17-planned-and-actual-profit.md) — `report_goals.go`. |
| REP-18 | 2026-12-24 | unchanged | [Goal difference and fulfilment](shared/reports/REP-18-goal-difference-and-fulfilment.md) — `goals.go`. |
| REP-20 | 2026-12-24 | unchanged | [Annual VAT turnover source](countries/cz/vat/REP-20-annual-vat-turnover-source.md) — `report_turnover.go`, `turnover.go`. |
| REP-21 | 2026-12-24 | unchanged | [Turnover after reverse charge](countries/cz/vat/REP-21-turnover-after-reverse-charge.md) — `report_turnover.go`, `turnover.go`. |
| REP-22 | 2026-12-24 | unchanged | [Turnover limit progress](countries/cz/vat/REP-22-turnover-limit-progress.md) — `report_turnover.go`, `turnover.go`. |
| REP-23 | 2026-12-24 | unchanged | [Dashboard period and unpaid values](shared/reports/REP-23-dashboard-period-and-unpaid-values.md) — `dashboard.go`. |
| REP-24 | 2026-12-24 | unchanged | [Unpaid and overdue cards](shared/reports/REP-24-unpaid-and-overdue-cards.md) — `unpaid.go`. |
| REP-26 | 2026-12-24 | unchanged | [Thirty-day cash-flow forecast](shared/reports/REP-26-thirty-day-cash-flow-forecast.md) — `cashflow.go`. |
| REP-29 | 2026-12-24 | unchanged | [Contact ranking order](shared/reports/REP-29-contact-ranking-order.md) — `ranking_totals.go`. |
| REP-30 | 2026-12-24 | unchanged | [Customer revenue ranking](shared/reports/REP-30-customer-revenue-ranking.md) — `report_rankings.go`. |
| REP-32 | 2026-12-24 | unchanged | [Supplier and creditor rankings](shared/reports/REP-32-supplier-and-creditor-rankings.md) — `report_rankings.go`. |
| REP-40 | 2026-12-24 | unchanged | [Deal currency conversion](shared/reports/REP-40-deal-currency-conversion.md) — references to `conversion_test.go`. |
| REP-47 | 2026-12-24 | unchanged | [Moving average acquisition cost](shared/inventory/REP-47-moving-average-acquisition-cost.md) — `inventory.go`, `valuation.go`. |
| REP-48 | 2026-12-24 | unchanged | [Stock valuation after issues](shared/inventory/REP-48-stock-valuation-after-issues.md) — `inventory.go`, `valuation.go`. |
| REP-49 | 2026-12-24 | unchanged | [Unit margin and percentage](shared/inventory/REP-49-unit-margin-and-percentage.md) — `inventory.go`. |
| REP-50 | 2026-12-24 | unchanged | [Monthly movement margin](shared/inventory/REP-50-monthly-movement-margin.md) — `inventory.go`. |
| REP-61 | 2026-12-24 | unchanged | [Monthly stock movement grouping](shared/inventory/REP-61-monthly-stock-movement-grouping.md) — `inventory.go`. |
| REP-62 | 2026-12-24 | unchanged | [Monthly goal storage and precision](shared/reports/REP-62-monthly-goal-storage-and-precision.md) — `report_goals.go`, `reports.go`. |
| SUP-03 | 2026-12-24 | unchanged | [Pricing regime fallback](shared/services/SUP-03-pricing-regime-fallback.md) — `calculate.go`. |
| SUP-04 | 2026-12-24 | unchanged | [Document unit lookup](shared/services/SUP-04-document-unit-lookup.md) — `documents.go`. |
| SUP-32 | 2026-12-24 | unchanged | [Current and annual estimate inputs](countries/cz/income-tax/SUP-32-current-and-annual-estimate-inputs.md) — `incometax.go`. |
| SUP-33 | 2026-12-24 | unchanged | [Signed deduction inputs](countries/cz/income-tax/SUP-33-signed-deduction-inputs.md) — `earnings.go`. |
| SUP-34 | 2026-12-24 | unchanged | [Percentage expense caps](countries/cz/income-tax/SUP-34-percentage-expense-caps.md) — `constants.go`, `earnings.go`. |
| SUP-35 | 2026-12-24 | unchanged | [Flat-tax band amounts](countries/cz/income-tax/SUP-35-flat-tax-band-amounts.md) — `incometax.go`, `rules_2025.go`, `rules_2026.go`, `rules_2027.go`. |
| SUP-36 | 2026-12-24 | unchanged | [Social advance prefill periods](countries/cz/income-tax/SUP-36-social-advance-prefill-periods.md) — `rules_2026.go`, `schedule.go`. |
| SUP-38 | 2026-12-24 | unchanged | [EU VAT grouping key](countries/cz/vat/SUP-38-eu-vat-grouping-key.md) — `documents.go`, `epo_forms.go`, `recapitulative.go`. |
| SUP-39 | 2026-12-24 | unchanged | [Proportional purchase reporting](countries/cz/vat/SUP-39-proportional-purchase-reporting.md) — `bands.go`, `control_statement.go`, `epo_forms.go`. |
| SUP-40 | 2026-12-24 | unchanged | [EPO return presence flags](countries/cz/vat/SUP-40-epo-return-presence-flags.md) — `epo_forms.go`, `epo_xml.go`, `return.go`, `return_totals.go`. |
| SUP-41 | 2026-12-24 | unchanged | [EPO filer field limits](countries/cz/vat/SUP-41-epo-filer-field-limits.md) — `epo_taxpayer.go`. |
| SUP-52 | 2026-12-24 | unchanged | [Report query windows](shared/services/SUP-52-report-query-windows.md) — references to `windows_test.go`. |
| SUP-53 | 2026-12-24 | unchanged | [Adjacent payment aggregation](shared/services/SUP-53-adjacent-payment-aggregation.md) — references to `payments_test.go`. |
| SUP-54 | 2026-12-24 | unchanged | [Tag and document order](shared/services/SUP-54-tag-and-document-order.md) — `tag_shares.go`, `tag_year.go`. |
| SUP-55 | 2026-12-24 | unchanged | [Ranking ties and limits](shared/services/SUP-55-ranking-ties-and-limits.md) — `ranking_totals.go`. |
| SUP-56 | 2026-12-24 | unchanged | [Missing versus zero plan adjustment](shared/services/SUP-56-missing-versus-zero-plan-adjustment.md) — `monthly.go`. |
| SUP-57 | 2026-12-24 | unchanged | [Cash flow interval rounding](shared/services/SUP-57-cash-flow-interval-rounding.md) — `cashflow.go`. |
| SUP-58 | 2026-12-24 | unchanged | [Inventory period filters](shared/services/SUP-58-inventory-period-filters.md) — `inventory.go`. |
| TAX-01 | 2026-12-24 | unchanged | [Income tax estimate period](countries/cz/income-tax/TAX-01-income-tax-estimate-period.md) — `constants.go`. |
| TAX-02 | 2026-12-24 | unchanged | [Income and expense recognition](countries/cz/income-tax/TAX-02-income-and-expense-recognition.md) — references to `report_ledger.go`. |
| TAX-03 | 2026-12-24 | unchanged | [Percentage expense allowance](countries/cz/income-tax/TAX-03-percentage-expense-allowance.md) — `constants.go`, `earnings.go`. |
| TAX-05 | 2026-12-24 | unchanged | [Gift deduction threshold](countries/cz/income-tax/TAX-05-gift-deduction-threshold.md) — `deductions.go`, `rules_2025.go`, `rules_2026.go`, `rules_2027.go`. |
| TAX-06 | 2026-12-24 | unchanged | [Housing loan interest](countries/cz/income-tax/TAX-06-housing-loan-interest.md) — `deductions.go`, `rules_2025.go`, `rules_2026.go`, `rules_2027.go`. |
| TAX-07 | 2026-12-24 | unchanged | [Retirement and care deductions](countries/cz/income-tax/TAX-07-retirement-and-care-deductions.md) — `deductions.go`, `rules_2025.go`, `rules_2026.go`, `rules_2027.go`. |
| TAX-08 | 2026-12-24 | unchanged | [Taxable base rounding](countries/cz/income-tax/TAX-08-taxable-base-rounding.md) — `deductions.go`. |
| TAX-09 | 2026-12-24 | unchanged | [Progressive personal income tax](countries/cz/income-tax/TAX-09-progressive-personal-income-tax.md) — `credits.go`, `rules_2025.go`, `rules_2026.go`, `rules_2027.go`. |
| TAX-10 | 2026-12-24 | unchanged | [Personal, spouse and EET credits](countries/cz/income-tax/TAX-10-personal-and-spouse-credits.md) — `credits.go`, `rules_2025.go`, `rules_2026.go`, `rules_2027.go`. |
| TAX-11 | 2026-12-24 | unchanged | [Child credits and bonus](countries/cz/income-tax/TAX-11-child-credits-and-bonus.md) — `credits.go`, `rules_2025.go`, `rules_2026.go`, `rules_2027.go`. |
| TAX-12 | 2026-12-24 | unchanged | [Minimum insurance advances](countries/cz/income-tax/TAX-12-minimum-insurance-advances.md) — `rules_2025.go`, `rules_2026.go`, `rules_2027.go`, `schedule.go`. |
| TAX-13 | 2026-12-24 | unchanged | [Social advance schedule](countries/cz/income-tax/TAX-13-social-advance-schedule.md) — `rules_2026.go`, `schedule.go`. |
| TAX-14 | 2026-12-24 | unchanged | [Insurance month counts](countries/cz/income-tax/TAX-14-insurance-month-counts.md) — `insurance.go`. |
| TAX-15 | 2026-12-24 | unchanged | [Secondary activity participation](countries/cz/income-tax/TAX-15-secondary-activity-participation.md) — `insurance.go`, `rules_2025.go`, `rules_2026.go`, `rules_2027.go`. |
| TAX-16 | 2026-12-24 | unchanged | [Social insurance contribution](countries/cz/income-tax/TAX-16-social-insurance-contribution.md) — `insurance.go`, `rules_2025.go`, `rules_2026.go`, `rules_2027.go`. |
| TAX-17 | 2026-12-24 | unchanged | [Health insurance contribution](countries/cz/income-tax/TAX-17-health-insurance-contribution.md) — `insurance.go`, `rules_2025.go`, `rules_2026.go`, `rules_2027.go`. |
| TAX-18 | 2026-12-24 | unchanged | [Flat-tax installments](countries/cz/income-tax/TAX-18-flat-tax-installments.md) — `flattax.go`, `incometax.go`, `rules_2025.go`, `rules_2026.go`, `rules_2027.go`. |
| TAX-19 | 2026-12-24 | unchanged | [EET OFF surcharge](countries/cz/income-tax/TAX-19-eet-off-surcharge.md) — `flattax.go`, `rules_2027.go`. |
| TAX-21 | 2026-12-24 | unchanged | [Advances paid to date](countries/cz/income-tax/TAX-21-advances-paid-to-date.md) — `advances.go`. |
| TAX-22 | 2026-12-24 | unchanged | [Current balance and annual shortfall](countries/cz/income-tax/TAX-22-current-balance-and-annual-shortfall.md) — `advances.go`. |
| TAX-23 | 2026-12-24 | unchanged | [VAT filing document selection](countries/cz/vat/TAX-23-vat-filing-document-selection.md) — `vat.go`. |
| TAX-24 | 2026-12-24 | unchanged | [Monthly and quarterly VAT periods](countries/cz/vat/TAX-24-monthly-and-quarterly-vat-periods.md) — `epo_xml.go`. |
| TAX-25 | 2026-12-24 | unchanged | [VAT partner region](countries/cz/vat/TAX-25-vat-partner-region.md) — `documents.go`. |
| TAX-26 | 2026-12-24 | unchanged | [VAT rate bands](countries/cz/vat/TAX-26-vat-rate-bands.md) — `epo_xml.go`, `rates.go`. |
| TAX-28 | 2026-12-24 | unchanged | [Partial VAT deduction](countries/cz/vat/TAX-28-partial-vat-deduction.md) — `bands.go`, `return.go`. |
| TAX-29 | 2026-12-24 | unchanged | [Ordinary VAT sales](countries/cz/vat/TAX-29-ordinary-vat-sales.md) — `return.go`. |
| TAX-30 | 2026-12-24 | unchanged | [Reverse-charge sales](countries/cz/vat/TAX-30-reverse-charge-sales.md) — `return.go`. |
| TAX-31 | 2026-12-24 | unchanged | [Reverse-charge purchases](countries/cz/vat/TAX-31-reverse-charge-purchases.md) — `documents.go`, `return.go`. |
| TAX-32 | 2026-12-24 | unchanged | [Input VAT return lines](countries/cz/vat/TAX-32-input-vat-return-lines.md) — `return.go`, `return_lines.go`. |
| TAX-33 | 2026-12-24 | unchanged | [VAT return line rounding](countries/cz/vat/TAX-33-vat-return-line-rounding.md) — `epo.go`, `epo_forms.go`, `return_totals.go`. |
| TAX-34 | 2026-12-24 | unchanged | [VAT payable or refundable](countries/cz/vat/TAX-34-vat-payable-or-refundable.md) — `epo_forms.go`, `return_totals.go`. |
| TAX-35 | 2026-12-24 | unchanged | [Control statement detail threshold](countries/cz/vat/TAX-35-control-statement-detail-threshold.md) — `control_statement.go`. |
| TAX-36 | 2026-12-24 | unchanged | [Reverse-charge control statement](countries/cz/vat/TAX-36-reverse-charge-control-statement.md) — `control_statement.go`, `epo_forms.go`. |
| TAX-37 | 2026-12-24 | unchanged | [EU recapitulative statement](countries/cz/vat/TAX-37-eu-recapitulative-statement.md) — `epo_forms.go`, `recapitulative.go`. |
| TAX-44 | 2026-12-24 | unchanged | [ISDOC advance allocation](countries/cz/isdoc/TAX-44-isdoc-advance-allocation.md) — references to `advances.go`. |
| TAX-56 | 2026-12-24 | unchanged | [EPO monetary field formatting](countries/cz/vat/TAX-56-epo-monetary-field-formatting.md) — `epo_forms.go`, `epo_xml.go`. |
| TAX-66 | 2026-12-24 | unchanged | [Annual secondary activity indicator](countries/cz/income-tax/TAX-66-annual-secondary-activity-indicator.md) — `incometax.go`. |
| TAX-68 | 2026-12-24 | unchanged | [EPO date formatting](countries/cz/vat/TAX-68-epo-date-formatting.md) — `epo_xml.go`. |
| TAX-69 | 2026-12-24 | unchanged | [EPO address fields](countries/cz/vat/TAX-69-epo-address-fields.md) — `epo_taxpayer.go`. |

## Report queries and coverage · 24 December 2026

[Financial SQL](sql.md) records the query boundaries and remaining questions. The actions apply the account and live-document filters before calling the query builders. The SQL and Go comparisons retain the distinct rounding points for REP-04 and TAX-28. Other entries below track relocated source or test references.

| ID | Date | Result | Evidence |
|---|---|---|---|
| ACT-19 | 2026-12-24 | unchanged | [Ledger movement amount](shared/actions/ACT-19-ledger-movement-amount.md) — source and test reference check. |
| ACT-25 | 2026-12-24 | unchanged | [Spouse deduction months](countries/cz/income-tax/ACT-25-spouse-deduction-months.md) — source and test reference check. |
| ACT-39 | 2026-12-24 | unchanged | [Report and export year choices](shared/actions/ACT-39-report-and-export-year-choices.md) — source and test reference check. |
| DATE-03 | 2026-12-24 | unchanged | [Invoice due and overdue days](shared/schedules/DATE-03-invoice-due-and-overdue-days.md) — source and test reference check. |
| DOC-01 | 2026-12-24 | unchanged | [Currency precision limits](shared/documents/DOC-01-currency-precision-limits.md) — source and test reference check. |
| DOC-10 | 2026-12-24 | unchanged | [Billable and free lines](shared/documents/DOC-10-billable-and-free-lines.md) — source and test reference check. |
| DOC-13 | 2026-12-24 | unchanged | [Tax-exclusive line totals](shared/documents/DOC-13-tax-exclusive-line-totals.md) — source and test reference check. |
| DOC-14 | 2026-12-24 | unchanged | [Tax-inclusive line bases](shared/documents/DOC-14-tax-inclusive-line-bases.md) — source and test reference check. |
| DOC-15 | 2026-12-24 | unchanged | [VAT groups and invoice totals](shared/documents/DOC-15-vat-groups-and-invoice-totals.md) — source and test reference check. |
| DOC-16 | 2026-12-24 | unchanged | [Whole-unit rounding after advances](shared/documents/DOC-16-whole-unit-rounding-after-advances.md) — source and test reference check. |
| DOC-19 | 2026-12-24 | unchanged | [Local currency totals](shared/documents/DOC-19-local-currency-totals.md) — source and test reference check. |
| DOC-23 | 2026-12-24 | unchanged | [Payment split across VAT rates](shared/payments/DOC-23-payment-split-across-vat-rates.md) — source and test reference check. |
| DOC-26 | 2026-12-24 | unchanged | [VAT balance after advances](shared/payments/DOC-26-vat-balance-after-advances.md) — SQL and Go comparison. |
| DOC-29 | 2026-12-24 | unchanged | [Bank movement amount](shared/payments/DOC-29-bank-movement-amount.md) — source and test reference check. |
| DOC-31 | 2026-12-24 | unchanged | [Payment matching tolerance](shared/payments/DOC-31-payment-matching-tolerance.md) — source and test reference check. |
| DOC-32 | 2026-12-24 | unchanged | [Booked payment total](shared/payments/DOC-32-booked-payment-total.md) — source and test reference check. |
| DOC-36 | 2026-12-24 | unchanged | [Paid status determination](shared/payments/DOC-36-paid-status-determination.md) — source and test reference check. |
| DOC-37 | 2026-12-24 | unchanged | [Payment completion date](shared/payments/DOC-37-payment-completion-date.md) — source and test reference check. |
| DOC-44 | 2026-12-24 | unchanged | [Payment removal and remaining coverage](shared/payments/DOC-44-payment-removal-and-remaining-coverage.md) — source and test reference check. |
| DOC-45 | 2026-12-24 | unchanged | [Clearing all booked payments](shared/payments/DOC-45-clearing-all-booked-payments.md) — source and test reference check. |
| DOC-53 | 2026-12-24 | unchanged | [Tax document settlement count](shared/payments/DOC-53-tax-document-settlement-count.md) — source and test reference check. |
| MOD-12 | 2026-12-24 | unchanged | [Invoice payment and due flags](shared/models/MOD-12-invoice-payment-and-due-flags.md) — source and test reference check. |
| MOD-13 | 2026-12-24 | unchanged | [Invoice tab membership](shared/models/MOD-13-invoice-tab-membership.md) — source and test reference check. |
| MOD-14 | 2026-12-24 | unchanged | [Expense overdue state](shared/models/MOD-14-expense-overdue-state.md) — source and test reference check. |
| MOD-15 | 2026-12-24 | unchanged | [Expense month window](shared/models/MOD-15-expense-month-window.md) — source and test reference check. |
| MOD-22 | 2026-12-24 | unchanged | [Czech expense percentage choices](countries/cz/income-tax/MOD-22-czech-expense-percentage-choices.md) — source and test reference check. |
| REP-01 | 2026-12-24 | unchanged | [Report date and VAT basis](shared/reports/REP-01-report-date-and-vat-basis.md) — query extraction. |
| REP-02 | 2026-12-24 | unchanged | [Invoiced income](shared/reports/REP-02-invoiced-income.md) — query extraction. |
| REP-03 | 2026-12-24 | unchanged | [Reportable expenses](shared/reports/REP-03-reportable-expenses.md) — query extraction. |
| REP-04 | 2026-12-24 | unchanged | [Expenses after deductible VAT](shared/reports/REP-04-expenses-after-deductible-vat.md) — query extraction. |
| REP-05 | 2026-12-24 | unchanged | [Cash receipts and payments](shared/reports/REP-05-cash-receipts-and-payments.md) — query extraction. |
| REP-06 | 2026-12-24 | unchanged | [VAT allocated to partial payments](shared/reports/REP-06-vat-allocated-to-partial-payments.md) — query extraction. |
| REP-07 | 2026-12-24 | unchanged | [Linked payment tax source](shared/reports/REP-07-linked-payment-tax-source.md) — query extraction. |
| REP-08 | 2026-12-24 | unchanged | [Paid cost after partial VAT deduction](shared/reports/REP-08-paid-cost-after-partial-vat-deduction.md) — query extraction. |
| REP-10 | 2026-12-24 | unchanged | [Rounded report rows and totals](shared/reports/REP-10-rounded-report-rows-and-totals.md) — query extraction. |
| REP-13 | 2026-12-24 | unchanged | [Primary report tag](shared/reports/REP-13-primary-report-tag.md) — query extraction. |
| REP-16 | 2026-12-24 | unchanged | [Suggested monthly plan](shared/reports/REP-16-suggested-monthly-plan.md) — source and test reference check. |
| REP-17 | 2026-12-24 | unchanged | [Planned and actual profit](shared/reports/REP-17-planned-and-actual-profit.md) — source and test reference check. |
| REP-19 | 2026-12-24 | unchanged | [MCP report totals](shared/reports/REP-19-mcp-report-totals.md) — source and test reference check. |
| REP-20 | 2026-12-24 | unchanged | [Annual VAT turnover source](countries/cz/vat/REP-20-annual-vat-turnover-source.md) — query extraction. |
| REP-21 | 2026-12-24 | unchanged | [Turnover after reverse charge](countries/cz/vat/REP-21-turnover-after-reverse-charge.md) — query extraction. |
| REP-22 | 2026-12-24 | unchanged | [Turnover limit progress](countries/cz/vat/REP-22-turnover-limit-progress.md) — query extraction. |
| REP-23 | 2026-12-24 | unchanged | [Dashboard period and unpaid values](shared/reports/REP-23-dashboard-period-and-unpaid-values.md) — source and test reference check. |
| REP-24 | 2026-12-24 | unchanged | [Unpaid and overdue cards](shared/reports/REP-24-unpaid-and-overdue-cards.md) — source and test reference check. |
| REP-25 | 2026-12-24 | unchanged | [Account balance and freshness](shared/reports/REP-25-account-balance-and-freshness.md) — source and test reference check. |
| REP-26 | 2026-12-24 | unchanged | [Thirty-day cash-flow forecast](shared/reports/REP-26-thirty-day-cash-flow-forecast.md) — source and test reference check. |
| REP-27 | 2026-12-24 | unchanged | [Scheduled cash-flow dates](shared/reports/REP-27-scheduled-cash-flow-dates.md) — source and test reference check. |
| REP-29 | 2026-12-24 | unchanged | [Contact ranking order](shared/reports/REP-29-contact-ranking-order.md) — source and test reference check. |
| REP-30 | 2026-12-24 | unchanged | [Customer revenue ranking](shared/reports/REP-30-customer-revenue-ranking.md) — query extraction. |
| REP-31 | 2026-12-24 | unchanged | [Net debtor ranking](shared/reports/REP-31-net-debtor-ranking.md) — query extraction. |
| REP-32 | 2026-12-24 | unchanged | [Supplier and creditor rankings](shared/reports/REP-32-supplier-and-creditor-rankings.md) — query extraction. |
| REP-42 | 2026-12-24 | unchanged | [Stock level and recent movement](shared/inventory/REP-42-stock-level-and-recent-movement.md) — SQL and Go comparison. |
| REP-48 | 2026-12-24 | unchanged | [Stock valuation after issues](shared/inventory/REP-48-stock-valuation-after-issues.md) — SQL and Go comparison. |
| REP-62 | 2026-12-24 | unchanged | [Monthly goal storage and precision](shared/reports/REP-62-monthly-goal-storage-and-precision.md) — source and test reference check. |
| REP-63 | 2026-12-24 | unchanged | [MCP report period validation](shared/reports/REP-63-mcp-report-period-validation.md) — source and test reference check. |
| SUP-03 | 2026-12-24 | unchanged | [Pricing regime fallback](shared/services/SUP-03-pricing-regime-fallback.md) — source and test reference check. |
| SUP-04 | 2026-12-24 | unchanged | [Document unit lookup](shared/services/SUP-04-document-unit-lookup.md) — source and test reference check. |
| SUP-32 | 2026-12-24 | unchanged | [Current and annual estimate inputs](countries/cz/income-tax/SUP-32-current-and-annual-estimate-inputs.md) — source and test reference check. |
| SUP-33 | 2026-12-24 | unchanged | [Signed deduction inputs](countries/cz/income-tax/SUP-33-signed-deduction-inputs.md) — source and test reference check. |
| SUP-34 | 2026-12-24 | unchanged | [Percentage expense caps](countries/cz/income-tax/SUP-34-percentage-expense-caps.md) — source and test reference check. |
| SUP-38 | 2026-12-24 | unchanged | [EU VAT grouping key](countries/cz/vat/SUP-38-eu-vat-grouping-key.md) — source and test reference check. |
| SUP-39 | 2026-12-24 | unchanged | [Proportional purchase reporting](countries/cz/vat/SUP-39-proportional-purchase-reporting.md) — source and test reference check. |
| SUP-40 | 2026-12-24 | unchanged | [EPO return presence flags](countries/cz/vat/SUP-40-epo-return-presence-flags.md) — source and test reference check. |
| SUP-41 | 2026-12-24 | unchanged | [EPO filer field limits](countries/cz/vat/SUP-41-epo-filer-field-limits.md) — source and test reference check. |
| TAX-01 | 2026-12-24 | unchanged | [Income tax estimate period](countries/cz/income-tax/TAX-01-income-tax-estimate-period.md) — source and test reference check. |
| TAX-02 | 2026-12-24 | unchanged | [Income and expense recognition](countries/cz/income-tax/TAX-02-income-and-expense-recognition.md) — query extraction. |
| TAX-03 | 2026-12-24 | unchanged | [Percentage expense allowance](countries/cz/income-tax/TAX-03-percentage-expense-allowance.md) — source and test reference check. |
| TAX-04 | 2026-12-24 | unchanged | [Saved deduction amounts](countries/cz/income-tax/TAX-04-saved-deduction-amounts.md) — source and test reference check. |
| TAX-05 | 2026-12-24 | unchanged | [Gift deduction threshold](countries/cz/income-tax/TAX-05-gift-deduction-threshold.md) — source and test reference check. |
| TAX-06 | 2026-12-24 | unchanged | [Housing loan interest](countries/cz/income-tax/TAX-06-housing-loan-interest.md) — source and test reference check. |
| TAX-07 | 2026-12-24 | unchanged | [Retirement and care deductions](countries/cz/income-tax/TAX-07-retirement-and-care-deductions.md) — source and test reference check. |
| TAX-08 | 2026-12-24 | unchanged | [Taxable base rounding](countries/cz/income-tax/TAX-08-taxable-base-rounding.md) — source and test reference check. |
| TAX-09 | 2026-12-24 | unchanged | [Progressive personal income tax](countries/cz/income-tax/TAX-09-progressive-personal-income-tax.md) — source and test reference check. |
| TAX-10 | 2026-12-24 | unchanged | [Personal, spouse and EET credits](countries/cz/income-tax/TAX-10-personal-and-spouse-credits.md) — source and test reference check. |
| TAX-11 | 2026-12-24 | unchanged | [Child credits and bonus](countries/cz/income-tax/TAX-11-child-credits-and-bonus.md) — source and test reference check. |
| TAX-12 | 2026-12-24 | unchanged | [Minimum insurance advances](countries/cz/income-tax/TAX-12-minimum-insurance-advances.md) — source and test reference check. |
| TAX-13 | 2026-12-24 | unchanged | [Social advance schedule](countries/cz/income-tax/TAX-13-social-advance-schedule.md) — source and test reference check. |
| TAX-14 | 2026-12-24 | unchanged | [Insurance month counts](countries/cz/income-tax/TAX-14-insurance-month-counts.md) — source and test reference check. |
| TAX-15 | 2026-12-24 | unchanged | [Secondary activity participation](countries/cz/income-tax/TAX-15-secondary-activity-participation.md) — source and test reference check. |
| TAX-16 | 2026-12-24 | unchanged | [Social insurance contribution](countries/cz/income-tax/TAX-16-social-insurance-contribution.md) — source and test reference check. |
| TAX-18 | 2026-12-24 | unchanged | [Flat-tax installments](countries/cz/income-tax/TAX-18-flat-tax-installments.md) — source and test reference check. |
| TAX-19 | 2026-12-24 | unchanged | [EET OFF surcharge](countries/cz/income-tax/TAX-19-eet-off-surcharge.md) — source and test reference check. |
| TAX-20 | 2026-12-24 | unchanged | [Income tax advance entry](countries/cz/income-tax/TAX-20-income-tax-advance-entry.md) — source and test reference check. |
| TAX-21 | 2026-12-24 | unchanged | [Advances paid to date](countries/cz/income-tax/TAX-21-advances-paid-to-date.md) — source and test reference check. |
| TAX-25 | 2026-12-24 | unchanged | [VAT partner region](countries/cz/vat/TAX-25-vat-partner-region.md) — source and test reference check. |
| TAX-26 | 2026-12-24 | unchanged | [VAT rate bands](countries/cz/vat/TAX-26-vat-rate-bands.md) — source and test reference check. |
| TAX-27 | 2026-12-24 | unchanged | [VAT filing exclusions](countries/cz/vat/TAX-27-vat-filing-exclusions.md) — source and test reference check. |
| TAX-28 | 2026-12-24 | unchanged | [Partial VAT deduction](countries/cz/vat/TAX-28-partial-vat-deduction.md) — SQL and Go comparison. |
| TAX-29 | 2026-12-24 | unchanged | [Ordinary VAT sales](countries/cz/vat/TAX-29-ordinary-vat-sales.md) — source and test reference check. |
| TAX-32 | 2026-12-24 | unchanged | [Input VAT return lines](countries/cz/vat/TAX-32-input-vat-return-lines.md) — source and test reference check. |
| TAX-33 | 2026-12-24 | unchanged | [VAT return line rounding](countries/cz/vat/TAX-33-vat-return-line-rounding.md) — source and test reference check. |
| TAX-34 | 2026-12-24 | unchanged | [VAT payable or refundable](countries/cz/vat/TAX-34-vat-payable-or-refundable.md) — source and test reference check. |
| TAX-35 | 2026-12-24 | unchanged | [Control statement detail threshold](countries/cz/vat/TAX-35-control-statement-detail-threshold.md) — source and test reference check. |
| TAX-37 | 2026-12-24 | unchanged | [EU recapitulative statement](countries/cz/vat/TAX-37-eu-recapitulative-statement.md) — source and test reference check. |
| TAX-38 | 2026-12-24 | unchanged | [VAT overview by rate](countries/cz/vat/TAX-38-vat-overview-by-rate.md) — source and test reference check. |
| TAX-41 | 2026-12-24 | unchanged | [Advance settlement in local currency](countries/cz/currency/TAX-41-advance-settlement-in-local-currency.md) — source and test reference check. |
| TAX-56 | 2026-12-24 | unchanged | [EPO monetary field formatting](countries/cz/vat/TAX-56-epo-monetary-field-formatting.md) — source and test reference check. |
| TAX-66 | 2026-12-24 | unchanged | [Annual secondary activity indicator](countries/cz/income-tax/TAX-66-annual-secondary-activity-indicator.md) — source and test reference check. |
| TAX-68 | 2026-12-24 | unchanged | [EPO date formatting](countries/cz/vat/TAX-68-epo-date-formatting.md) — source and test reference check. |
| TAX-69 | 2026-12-24 | unchanged | [EPO address fields](countries/cz/vat/TAX-69-epo-address-fields.md) — source and test reference check. |

## Calculation boundary cases · 24 December 2026

The decimal formatter already omits the sign of zero. Discount calculation uses the same fixed exchange rate of one and rejects invalid percentages. Both invoice builds now share the refusal path. Converted totals still reject rounding without a matching exchange rate. The tests below check these boundaries without changing the registered formulas.

| ID | Date | Result | Evidence |
|---|---|---|---|
| ACT-66 | 2026-12-24 | unchanged | [MCP deal amount and rate precision](shared/actions/ACT-66-mcp-deal-amount-and-rate-precision.md#tests) |
| DOC-01 | 2026-12-24 | unchanged | [Currency precision limits](shared/documents/DOC-01-currency-precision-limits.md#tests) |
| DOC-02 | 2026-12-24 | unchanged | [Percentage point conversion](shared/documents/DOC-02-percentage-point-conversion.md#tests) |
| DOC-06 | 2026-12-24 | unchanged | [Default local currency](shared/documents/DOC-06-default-local-currency.md#tests) |
| DOC-09 | 2026-12-24 | unchanged | [Document exchange rate](shared/documents/DOC-09-document-exchange-rate.md#tests) |
| DOC-10 | 2026-12-24 | unchanged | [Billable and free lines](shared/documents/DOC-10-billable-and-free-lines.md#tests) |
| DOC-14 | 2026-12-24 | unchanged | [Tax-inclusive line bases](shared/documents/DOC-14-tax-inclusive-line-bases.md#tests) |
| DOC-15 | 2026-12-24 | unchanged | [VAT groups and invoice totals](shared/documents/DOC-15-vat-groups-and-invoice-totals.md#tests) |
| DOC-16 | 2026-12-24 | unchanged | [Whole-unit rounding after advances](shared/documents/DOC-16-whole-unit-rounding-after-advances.md#tests) |
| DOC-18 | 2026-12-24 | unchanged | [Discount by VAT rate](shared/documents/DOC-18-discount-by-vat-rate.md#tests) |
| DOC-19 | 2026-12-24 | unchanged | [Local currency totals](shared/documents/DOC-19-local-currency-totals.md#tests) |
| DOC-23 | 2026-12-24 | unchanged | [Payment split across VAT rates](shared/payments/DOC-23-payment-split-across-vat-rates.md#tests) |
| REP-62 | 2026-12-24 | unchanged | [Monthly goal storage and precision](shared/reports/REP-62-monthly-goal-storage-and-precision.md#tests) |
| SUP-04 | 2026-12-24 | unchanged | [Document unit lookup](shared/services/SUP-04-document-unit-lookup.md#tests) |
| TAX-56 | 2026-12-24 | unchanged | [EPO monetary field formatting](countries/cz/vat/TAX-56-epo-monetary-field-formatting.md#tests) |

## Scenario corrections

24 December 2026. Each link leads to the current implementation, worked example, scope and executable checks. The [scenario audit](combination-audit.md) preserves the initial reproductions. Verification applies to the inputs and periods on the individual pages.

| ID | Date | Result | Evidence |
|---|---|---|---|
| ACT-07 | 2026-12-24 | product | [Payment filter boundaries](shared/actions/ACT-07-payment-filter-boundaries.md) |
| ACT-16 | 2026-12-24 | verified | [Expense cash voucher](shared/actions/ACT-16-expense-cash-voucher.md) · [Source](https://www.zakonyprolidi.cz/cs/1991-563#p11) |
| ACT-17 | 2026-12-24 | verified | [Invoice cash receipt](shared/actions/ACT-17-invoice-cash-receipt.md) · [Source](https://www.zakonyprolidi.cz/cs/2012-89#p1949) |
| ACT-22 | 2026-12-24 | product | [Invoice settlement after edits](shared/actions/ACT-22-invoice-settlement-after-edits.md) |
| ACT-23 | 2026-12-24 | product | [Expense settlement after edits](shared/actions/ACT-23-expense-settlement-after-edits.md) |
| ACT-32 | 2026-12-24 | product | [Deal reminder cutoff](shared/actions/ACT-32-deal-reminder-cutoff.md) |
| ACT-33 | 2026-12-24 | product | [Task and movement badges](shared/actions/ACT-33-task-and-movement-badges.md) |
| ACT-34 | 2026-12-24 | product | [EET waiting tasks](countries/cz/eet/ACT-34-eet-waiting-tasks.md) |
| ACT-51 | 2026-12-24 | product | [VAT issue counts](countries/cz/vat/ACT-51-vat-issue-counts.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p73) |
| ACT-65 | 2026-12-24 | product | [Task scan revision](shared/actions/ACT-65-task-scan-revision.md) |
| ACT-69 | 2026-12-24 | product | [New expense date and quantity defaults](shared/actions/ACT-69-new-expense-date-and-quantity-defaults.md) |
| BANK-05 | 2026-12-24 | product | [GPC amounts and dates](shared/banking/BANK-05-gpc-amounts-and-dates.md) |
| CZ-01 | 2026-12-24 | product | [Turnover gauge angle](countries/cz/vat/CZ-01-turnover-gauge-angle.md) |
| CZ-02 | 2026-12-24 | product | [VAT statement quarter grouping](countries/cz/vat/CZ-02-vat-statement-quarter-grouping.md) |
| DATE-01 | 2026-12-24 | product | [Document due dates](shared/schedules/DATE-01-document-due-dates.md) |
| DATE-02 | 2026-12-24 | product | [Quote expiration](shared/schedules/DATE-02-quote-expiration.md) |
| DATE-10 | 2026-12-24 | product | [Expense reminder date](shared/schedules/DATE-10-expense-reminder-date.md) |
| DATE-14 | 2026-12-24 | product | [Recurrence interval and payment term bounds](shared/schedules/DATE-14-recurrence-interval-and-payment-term-bounds.md) |
| DOC-07 | 2026-12-24 | verified | [Effective VAT rates](shared/documents/DOC-07-effective-vat-rates.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p47) |
| DOC-08 | 2026-12-24 | partial | [Exchange rate lookup](shared/documents/DOC-08-exchange-rate-lookup.md) · [Source](https://www.zakonyprolidi.cz/cs/1991-563#p24c) |
| DOC-09 | 2026-12-24 | partial | [Document exchange rate](shared/documents/DOC-09-document-exchange-rate.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p4) |
| DOC-10 | 2026-12-24 | product | [Billable and free lines](shared/documents/DOC-10-billable-and-free-lines.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p29) |
| DOC-11 | 2026-12-24 | partial | [VAT mode selection](shared/documents/DOC-11-vat-mode-selection.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p92a) |
| DOC-12 | 2026-12-24 | partial | [Cross-border zero-rate classification](shared/documents/DOC-12-cross-border-zero-rate-classification.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p64) |
| DOC-19 | 2026-12-24 | verified | [Local currency totals](shared/documents/DOC-19-local-currency-totals.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101) |
| DOC-20 | 2026-12-24 | product | [Due and expiry dates](shared/documents/DOC-20-due-and-expiry-dates.md) · [Source](https://www.zakonyprolidi.cz/cs/2012-89#p1963) |
| DOC-21 | 2026-12-24 | verified | [Correction direction](shared/documents/DOC-21-correction-direction.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101) |
| DOC-23 | 2026-12-24 | partial | [Payment split across VAT rates](shared/payments/DOC-23-payment-split-across-vat-rates.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p20a) |
| DOC-24 | 2026-12-24 | partial | [Tax document for an advance payment](shared/payments/DOC-24-tax-document-for-an-advance-payment.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p20a) |
| DOC-25 | 2026-12-24 | product | [Unapplied proforma payments](shared/payments/DOC-25-unapplied-proforma-payments.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p20a) |
| DOC-26 | 2026-12-24 | partial | [VAT balance after advances](shared/payments/DOC-26-vat-balance-after-advances.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101) |
| DOC-27 | 2026-12-24 | partial | [Local settlement by VAT group](shared/payments/DOC-27-local-settlement-by-vat-group.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101) |
| DOC-28 | 2026-12-24 | product | [Payment defaults and direction](shared/payments/DOC-28-payment-defaults-and-direction.md) · [Source](https://www.zakonyprolidi.cz/cs/2012-89#p1930) |
| DOC-30 | 2026-12-24 | verified | [Local value of a payment](shared/payments/DOC-30-local-value-of-a-payment.md) · [Source](https://www.zakonyprolidi.cz/cs/1991-563#p24c) |
| DOC-37 | 2026-12-24 | verified | [Payment completion date](shared/payments/DOC-37-payment-completion-date.md) · [Source](https://www.zakonyprolidi.cz/cs/2012-89#p1957) |
| DOC-43 | 2026-12-24 | verified | [Electronic invoice preparation](shared/documents/DOC-43-electronic-invoice-preparation.md) · [Source](https://docs.peppol.eu/poacc/billing/3.0/rules/ubl-tc434/BR-CO-16/) |
| DOC-46 | 2026-12-24 | product | [Payment account currency eligibility](shared/payments/DOC-46-payment-account-currency-eligibility.md) |
| DOC-47 | 2026-12-24 | product | [Expense payment quote inputs](shared/payments/DOC-47-expense-payment-quote-inputs.md) |
| DOC-48 | 2026-12-24 | product | [Document currency after payment](shared/documents/DOC-48-document-currency-after-payment.md) |
| DOC-49 | 2026-12-24 | partial | [Automatic final invoice date](shared/payments/DOC-49-automatic-final-invoice-date.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p21) |
| DOC-50 | 2026-12-24 | product | [Tax document eligibility per proforma payment](shared/payments/DOC-50-tax-document-eligibility-per-proforma-payment.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p20a) |
| DOC-51 | 2026-12-24 | product | [Advance tax document edit limit](shared/payments/DOC-51-advance-tax-document-edit-limit.md) |
| DOC-52 | 2026-12-24 | product | [Rechecking an untaxed advance](shared/payments/DOC-52-rechecking-an-untaxed-advance.md) |
| DOC-54 | 2026-12-24 | verified | [VAT selection in expense ISDOC exports](shared/documents/DOC-54-vat-selection-in-expense-isdoc-exports.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p29) |
| MOD-01 | 2026-12-24 | product | [Inventory price precision](shared/models/MOD-01-inventory-price-precision.md) |
| MOD-02 | 2026-12-24 | product | [Inventory movement scale and direction](shared/models/MOD-02-inventory-movement-scale-and-direction.md) |
| MOD-06 | 2026-12-24 | product | [Tax form boundaries](countries/cz/income-tax/MOD-06-tax-form-boundaries.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p15) |
| MOD-10 | 2026-12-24 | product | [Report query period bounds](shared/models/MOD-10-report-query-period-bounds.md) |
| OPS-01 | 2026-12-24 | product | [List page sizes](shared/operations/OPS-01-list-page-sizes.md) |
| OPS-21 | 2026-12-24 | product | [Exchange feed timeout](countries/cz/currency/OPS-21-exchange-feed-timeout.md) |
| REP-03 | 2026-12-24 | verified | [Reportable expenses](shared/reports/REP-03-reportable-expenses.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p7b) |
| REP-04 | 2026-12-24 | partial | [Expenses after deductible VAT](shared/reports/REP-04-expenses-after-deductible-vat.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p72) |
| REP-05 | 2026-12-24 | partial | [Cash receipts and payments](shared/reports/REP-05-cash-receipts-and-payments.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p38) |
| REP-07 | 2026-12-24 | partial | [Linked payment tax source](shared/reports/REP-07-linked-payment-tax-source.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p20a) |
| REP-08 | 2026-12-24 | verified | [Paid cost after partial VAT deduction](shared/reports/REP-08-paid-cost-after-partial-vat-deduction.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p73) |
| REP-20 | 2026-12-24 | partial | [Annual VAT turnover source](countries/cz/vat/REP-20-annual-vat-turnover-source.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p6) |
| REP-21 | 2026-12-24 | partial | [VAT turnover by place of supply and eligibility](countries/cz/vat/REP-21-turnover-after-reverse-charge.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p4a) |
| REP-22 | 2026-12-24 | verified | [Turnover limit progress](countries/cz/vat/REP-22-turnover-limit-progress.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p6) |
| REP-42 | 2026-12-24 | product | [Stock level and recent movement](shared/inventory/REP-42-stock-level-and-recent-movement.md) |
| REP-43 | 2026-12-24 | product | [Negative stock guard](shared/inventory/REP-43-negative-stock-guard.md) |
| REP-45 | 2026-12-24 | product | [Manual inventory movement](shared/inventory/REP-45-manual-inventory-movement.md) |
| REP-46 | 2026-12-24 | product | [Stock changes from documents](shared/inventory/REP-46-stock-changes-from-documents.md) |
| REP-47 | 2026-12-24 | verified | [Moving average acquisition cost](shared/inventory/REP-47-moving-average-acquisition-cost.md) · [Source](https://www.zakonyprolidi.cz/cs/1991-563#p25) |
| REP-48 | 2026-12-24 | verified | [Stock valuation after issues](shared/inventory/REP-48-stock-valuation-after-issues.md) · [Source](https://www.zakonyprolidi.cz/cs/1991-563#p25) |
| REP-51 | 2026-12-24 | product | [Opening stock movement](shared/inventory/REP-51-opening-stock-movement.md) |
| REP-52 | 2026-12-24 | product | [Inventory cleanup counts](shared/inventory/REP-52-inventory-cleanup-counts.md) |
| REP-53 | 2026-12-24 | product | [Stock decreases after document edits](shared/inventory/REP-53-stock-decreases-after-document-edits.md) |
| REP-54 | 2026-12-24 | product | [Movement quantity and batch bounds](shared/inventory/REP-54-movement-quantity-and-batch-bounds.md) |
| REP-55 | 2026-12-24 | product | [MCP stock movement precision](shared/inventory/REP-55-mcp-stock-movement-precision.md) |
| REP-56 | 2026-12-24 | product | [Inventory suggestion prices by document and currency](shared/inventory/REP-56-inventory-suggestion-prices-by-document-and-currency.md) |
| REP-57 | 2026-12-24 | product | [Catalogue unit price precision and foreign entries](shared/inventory/REP-57-catalogue-unit-price-precision-and-foreign-entries.md) |
| REP-60 | 2026-12-24 | product | [Stock movement edit and copy defaults](shared/inventory/REP-60-stock-movement-edit-and-copy-defaults.md) |
| SUP-12 | 2026-12-24 | verified | Existing scope retained for [Payment reference limits](shared/services/SUP-12-payment-reference-limits.md) · [Source](https://qr-platba.cz/pro-vyvojare/specifikace-formatu/) |
| SUP-17 | 2026-12-24 | product | [GPC movement identity and account](shared/services/SUP-17-gpc-movement-identity-and-account.md) |
| SUP-34 | 2026-12-24 | verified | [Percentage expense caps](countries/cz/income-tax/SUP-34-percentage-expense-caps.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p7) |
| SUP-35 | 2026-12-24 | verified | [Flat-tax band amounts](countries/cz/income-tax/SUP-35-flat-tax-band-amounts.md) · [Source](https://financnisprava.gov.cz/cs/dane/dane/dan-z-prijmu/pausalni-dan/informace-k-institutu-pausalni-dane-pro-rok) |
| SUP-37 | 2026-12-24 | product | [VAT filing issue priority](countries/cz/vat/SUP-37-vat-filing-issue-priority.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p73) |
| SUP-38 | 2026-12-24 | verified | [EU VAT grouping key](countries/cz/vat/SUP-38-eu-vat-grouping-key.md) · [Source](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHSHV) |
| SUP-39 | 2026-12-24 | verified | [Proportional purchase reporting](countries/cz/vat/SUP-39-proportional-purchase-reporting.md) · [Source](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHKH1) |
| SUP-40 | 2026-12-24 | partial | [EPO return presence flags](countries/cz/vat/SUP-40-epo-return-presence-flags.md) · [Source](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3) |
| SUP-41 | 2026-12-24 | verified | [EPO filer field limits](countries/cz/vat/SUP-41-epo-filer-field-limits.md) · [Source](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3) |
| SUP-42 | 2026-12-24 | verified | Existing scope retained for [EET timing boundaries](countries/cz/eet/SUP-42-eet-timing-boundaries.md) · [Source](https://eet.gov.cz/assets/cs/cmsmedia/pro-vyvojare/CAEET_postupy_zadost_certifikat_v2.pdf#page=5) |
| SUP-43 | 2026-12-24 | verified | Existing scope retained for [ISDOC currency and total selection](countries/cz/isdoc/SUP-43-isdoc-currency-and-total-selection.md) · [Source](https://isdoc.cz/6.0.2/doc/isdoc.html) |
| SUP-44 | 2026-12-24 | product | [ISDOC foreign line recovery](countries/cz/isdoc/SUP-44-isdoc-foreign-line-recovery.md) · [Source](https://isdoc.cz/6.0.2/doc/isdoc.html) |
| SUP-45 | 2026-12-24 | partial | [ISDOC tax and unit defaults](countries/cz/isdoc/SUP-45-isdoc-tax-and-unit-defaults.md) · [Source](https://isdoc.cz/6.0.2/doc/isdoc.html) |
| SUP-46 | 2026-12-24 | verified | [ISDOC export currency fields](countries/cz/isdoc/SUP-46-isdoc-export-currency-fields.md) · [Source](https://isdoc.cz/6.0.2/doc/isdoc.html) |
| SUP-47 | 2026-12-24 | verified | [ISDOC document identity](countries/cz/isdoc/SUP-47-isdoc-document-identity.md) · [Source](https://isdoc.cz/6.0.2/doc/isdoc.html) |
| SUP-48 | 2026-12-24 | verified | [ISDOC line rates and unit prices](countries/cz/isdoc/SUP-48-isdoc-line-rates-and-unit-prices.md) · [Source](https://isdoc.cz/6.0.2/doc-en/isdoc-invoice-6_0_2_xsd) |
| SUP-49 | 2026-12-24 | verified | [ISDOC credit note signs](countries/cz/isdoc/SUP-49-isdoc-credit-note-signs.md) · [Source](https://isdoc.cz/6.0.2/doc/isdoc.html) |
| SUP-50 | 2026-12-24 | verified | [ISDOC local totals after advances](countries/cz/isdoc/SUP-50-isdoc-local-totals-after-advances.md) · [Source](https://isdoc.cz/6.0.2/doc/isdoc.html) |
| SUP-51 | 2026-12-24 | verified | [ISDOC payment instructions](countries/cz/isdoc/SUP-51-isdoc-payment-instructions.md) · [Source](https://isdoc.cz/6.0.2/doc-en/isdoc-invoice-6_0_2_xsd) |
| TAX-01 | 2026-12-24 | product | [Income tax estimate period](countries/cz/income-tax/TAX-01-income-tax-estimate-period.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p16b) |
| TAX-02 | 2026-12-24 | partial | [Income and expense recognition](countries/cz/income-tax/TAX-02-income-and-expense-recognition.md) · [Source](https://www.zakonyprolidi.cz/cs/1991-563#p3) |
| TAX-03 | 2026-12-24 | verified | [Percentage expense allowance](countries/cz/income-tax/TAX-03-percentage-expense-allowance.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p7) |
| TAX-04 | 2026-12-24 | product | [Saved deduction amounts](countries/cz/income-tax/TAX-04-saved-deduction-amounts.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p15) |
| TAX-05 | 2026-12-24 | verified | [Gift deduction threshold](countries/cz/income-tax/TAX-05-gift-deduction-threshold.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p15) |
| TAX-06 | 2026-12-24 | partial | [Housing loan interest](countries/cz/income-tax/TAX-06-housing-loan-interest.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p15) |
| TAX-07 | 2026-12-24 | verified | [Retirement and care deductions](countries/cz/income-tax/TAX-07-retirement-and-care-deductions.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p15) |
| TAX-08 | 2026-12-24 | verified | [Taxable base rounding](countries/cz/income-tax/TAX-08-taxable-base-rounding.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p16) |
| TAX-09 | 2026-12-24 | verified | [Progressive personal income tax](countries/cz/income-tax/TAX-09-progressive-personal-income-tax.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p16) |
| TAX-10 | 2026-12-24 | verified | [Personal, spouse and EET credits](countries/cz/income-tax/TAX-10-personal-and-spouse-credits.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p35ba) |
| TAX-11 | 2026-12-24 | verified | [Child credits and bonus](countries/cz/income-tax/TAX-11-child-credits-and-bonus.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p35c) |
| TAX-14 | 2026-12-24 | verified | [Insurance month counts](countries/cz/income-tax/TAX-14-insurance-month-counts.md) · [Source](https://www.zakonyprolidi.cz/cs/1995-155#p10) |
| TAX-15 | 2026-12-24 | verified | [Secondary activity participation](countries/cz/income-tax/TAX-15-secondary-activity-participation.md) · [Source](https://www.zakonyprolidi.cz/cs/1995-155#p10) |
| TAX-16 | 2026-12-24 | partial | [Social insurance contribution](countries/cz/income-tax/TAX-16-social-insurance-contribution.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-589#p5b) |
| TAX-17 | 2026-12-24 | verified | [Health insurance contribution](countries/cz/income-tax/TAX-17-health-insurance-contribution.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-592#p2) |
| TAX-18 | 2026-12-24 | verified | [Flat-tax installments](countries/cz/income-tax/TAX-18-flat-tax-installments.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p38lk) |
| TAX-20 | 2026-12-24 | verified | [Income tax advance entry](countries/cz/income-tax/TAX-20-income-tax-advance-entry.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p38a) |
| TAX-21 | 2026-12-24 | product | [Advances paid to date](countries/cz/income-tax/TAX-21-advances-paid-to-date.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p38a) |
| TAX-22 | 2026-12-24 | product | [Current balance and annual shortfall](countries/cz/income-tax/TAX-22-current-balance-and-annual-shortfall.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p38ll) |
| TAX-23 | 2026-12-24 | partial | [VAT filing document selection](countries/cz/vat/TAX-23-vat-filing-document-selection.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p73) |
| TAX-24 | 2026-12-24 | partial | [Monthly and quarterly VAT periods](countries/cz/vat/TAX-24-monthly-and-quarterly-vat-periods.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-25 | 2026-12-24 | partial | [VAT partner region](countries/cz/vat/TAX-25-vat-partner-region.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p7) |
| TAX-27 | 2026-12-24 | product | [VAT filing exclusions](countries/cz/vat/TAX-27-vat-filing-exclusions.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-28 | 2026-12-24 | partial | [Partial VAT deduction](countries/cz/vat/TAX-28-partial-vat-deduction.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p72) |
| TAX-29 | 2026-12-24 | partial | [Ordinary VAT sales](countries/cz/vat/TAX-29-ordinary-vat-sales.md) · [Source](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3) |
| TAX-30 | 2026-12-24 | partial | [Reverse-charge sales](countries/cz/vat/TAX-30-reverse-charge-sales.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-31 | 2026-12-24 | partial | [Reverse-charge purchases](countries/cz/vat/TAX-31-reverse-charge-purchases.md) · [Source](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3) |
| TAX-32 | 2026-12-24 | partial | [Input VAT return lines](countries/cz/vat/TAX-32-input-vat-return-lines.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p72) |
| TAX-33 | 2026-12-24 | partial | [VAT return line rounding](countries/cz/vat/TAX-33-vat-return-line-rounding.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-34 | 2026-12-24 | partial | [VAT payable or refundable](countries/cz/vat/TAX-34-vat-payable-or-refundable.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p84) |
| TAX-35 | 2026-12-24 | verified | [Control statement detail threshold](countries/cz/vat/TAX-35-control-statement-detail-threshold.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-36 | 2026-12-24 | partial | [Reverse-charge control statement](countries/cz/vat/TAX-36-reverse-charge-control-statement.md) · [Source](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHKH1) |
| TAX-37 | 2026-12-24 | partial | [EU recapitulative statement](countries/cz/vat/TAX-37-eu-recapitulative-statement.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p102) |
| TAX-38 | 2026-12-24 | product | [VAT overview by rate](countries/cz/vat/TAX-38-vat-overview-by-rate.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-39 | 2026-12-24 | verified | [ČNB rate per currency unit](countries/cz/currency/TAX-39-cnb-rate-per-currency-unit.md) · [Source](https://www.cnb.cz/en/financial-markets/foreign-exchange-market/central-bank-exchange-rate-fixing/central-bank-exchange-rate-fixing/) |
| TAX-40 | 2026-12-24 | verified | [Invoice conversion into local currency](countries/cz/currency/TAX-40-invoice-conversion-into-local-currency.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101) |
| TAX-41 | 2026-12-24 | verified | [Advance settlement in local currency](countries/cz/currency/TAX-41-advance-settlement-in-local-currency.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101) |
| TAX-42 | 2026-12-24 | verified | [ISDOC exchange-rate units](countries/cz/isdoc/TAX-42-isdoc-exchange-rate-units.md) · [Source](https://isdoc.cz/6.0.2/doc-en/isdoc-invoice-6_0_2_xsd) |
| TAX-43 | 2026-12-24 | product | [ISDOC unit price reconstruction](countries/cz/isdoc/TAX-43-isdoc-unit-price-reconstruction.md) · [Source](https://isdoc.cz/6.0.2/doc-en/isdoc-invoice-6_0_2_xsd) |
| TAX-44 | 2026-12-24 | verified | [ISDOC advance allocation](countries/cz/isdoc/TAX-44-isdoc-advance-allocation.md) · [Source](https://isdoc.cz/6.0.2/doc/isdoc.html) |
| TAX-45 | 2026-12-24 | verified | [ISDOC amount payable](countries/cz/isdoc/TAX-45-isdoc-amount-payable.md) · [Source](https://isdoc.cz/6.0.2/doc/isdoc.html) |
| TAX-46 | 2026-12-24 | verified | [Czech IBAN construction](countries/cz/banking/TAX-46-czech-iban-construction.md) · [Source](https://e-sbirka.gov.cz/sb/2011/169) |
| TAX-48 | 2026-12-24 | verified | [QR payment amount](countries/cz/banking/TAX-48-qr-payment-amount.md) · [Source](https://qr-platba.cz/pro-vyvojare/specifikace-formatu/) |
| TAX-49 | 2026-12-24 | partial | [EET sale amount](countries/cz/eet/TAX-49-eet-sale-amount.md) · [Source](https://www.zakonyprolidi.cz/cs/2026-180#p16) |
| TAX-50 | 2026-12-24 | partial | [EET reversal amount](countries/cz/eet/TAX-50-eet-reversal-amount.md) · [Source](https://www.zakonyprolidi.cz/cs/2026-180#p8) |
| TAX-51 | 2026-12-24 | verified | [EET receipt amount and time](countries/cz/eet/TAX-51-eet-receipt-amount-and-time.md) · [Source](https://www.zakonyprolidi.cz/cs/2026-180#p17) |
| TAX-52 | 2026-12-24 | verified | [EET delivery attempts](countries/cz/eet/TAX-52-eet-delivery-attempts.md) · [Source](https://eet.gov.cz/assets/cs/cmsmedia/pro-vyvojare/EET_popis_rozhrani_v1.2b_EN.pdf#page=23) |
| TAX-55 | 2026-12-24 | product | [Abandoned EET sale cleanup](countries/cz/eet/TAX-55-abandoned-eet-sale-cleanup.md) · [Source](https://www.zakonyprolidi.cz/cs/2026-180#p20) |
| TAX-56 | 2026-12-24 | verified | [EPO monetary field formatting](countries/cz/vat/TAX-56-epo-monetary-field-formatting.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-57 | 2026-12-24 | product | [ISDOC unit price precision](countries/cz/isdoc/TAX-57-isdoc-unit-price-precision.md) · [Source](https://isdoc.cz/6.0.2/doc-en/isdoc-invoice-6_0_2_xsd) |
| TAX-58 | 2026-12-24 | verified | [ISDOC credit note signs](countries/cz/isdoc/TAX-58-isdoc-credit-note-signs.md) · [Source](https://isdoc.cz/6.0.2/doc/isdoc.html) |
| TAX-59 | 2026-12-24 | verified | [QR payment message length](countries/cz/banking/TAX-59-qr-payment-message-length.md) · [Source](https://qr-platba.cz/pro-vyvojare/specifikace-formatu/) |
| TAX-60 | 2026-12-24 | verified | [QR payment account and currency selection](countries/cz/banking/TAX-60-qr-payment-account-and-currency-selection.md) · [Source](https://qr-platba.cz/pro-vyvojare/specifikace-formatu/) |
| TAX-61 | 2026-12-24 | verified | Existing scope retained for [EET identifier length checks](countries/cz/eet/TAX-61-eet-identifier-length-checks.md) · [Source](https://eet.gov.cz/assets/cs/cmsmedia/pro-vyvojare/EET_popis_rozhrani_v1.2b_EN.pdf#page=23) |
| TAX-62 | 2026-12-24 | verified | [EET verification payment](countries/cz/eet/TAX-62-eet-verification-payment.md) · [Source](https://eet.gov.cz/assets/cs/cmsmedia/pro-vyvojare/EET_popis_rozhrani_v1.2b_EN.pdf#page=23) |
| TAX-63 | 2026-12-24 | product | [EET certificate upload limits](countries/cz/eet/TAX-63-eet-certificate-upload-limits.md) · [Source](https://eet.gov.cz/assets/cs/cmsmedia/pro-vyvojare/CAEET_postupy_zadost_certifikat_v2.pdf#page=5) |
| TAX-64 | 2026-12-24 | verified | [ISDOC calendar date extraction](countries/cz/isdoc/TAX-64-isdoc-calendar-date-extraction.md) · [Source](https://isdoc.cz/6.0.2/doc-en/isdoc-invoice-6_0_2_xsd) |
| TAX-65 | 2026-12-24 | product | [ISDOC payment detail selection](countries/cz/isdoc/TAX-65-isdoc-payment-detail-selection.md) · [Source](https://isdoc.cz/6.0.2/doc-en/isdoc-invoice-6_0_2_xsd) |
| TAX-67 | 2026-12-24 | product | [Recent EET sales selection](countries/cz/eet/TAX-67-recent-eet-sales-selection.md) · [Source](https://www.zakonyprolidi.cz/cs/2026-180#p17) |
| TAX-69 | 2026-12-24 | verified | [EPO address fields](countries/cz/vat/TAX-69-epo-address-fields.md) · [Source](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3) |
| WEB-02 | 2026-12-24 | product | [Payment amount equality](shared/browser/WEB-02-payment-amount-equality.md) |
| WEB-06 | 2026-12-24 | product | [Invalid line editors](shared/browser/WEB-06-invalid-line-editors.md) |
| WEB-07 | 2026-12-24 | product | [Document line editing](shared/browser/WEB-07-document-line-editing.md) |
| WEB-08 | 2026-12-24 | product | [VAT option matching](shared/browser/WEB-08-vat-option-matching.md) |
| WEB-09 | 2026-12-24 | product | [Rate precision by view](shared/browser/WEB-09-rate-precision-by-view.md) |
| WEB-13 | 2026-12-24 | product | [Stock fields and display](shared/browser/WEB-13-stock-fields-and-display.md) |
| WEB-14 | 2026-12-24 | product | [Invoice line detail](shared/browser/WEB-14-invoice-line-detail.md) |
| WEB-15 | 2026-12-24 | product | [Tax and rounding visibility](shared/browser/WEB-15-tax-and-rounding-visibility.md) |
| WEB-16 | 2026-12-24 | product | [Remaining payment actions](shared/browser/WEB-16-remaining-payment-actions.md) |
| WEB-17 | 2026-12-24 | product | [Expense option count](shared/browser/WEB-17-expense-option-count.md) |
| WEB-23 | 2026-12-24 | product | [Month and quarter choices](shared/browser/WEB-23-month-and-quarter-choices.md) |
| WEB-24 | 2026-12-24 | product | [Payment term controls](shared/browser/WEB-24-payment-term-controls.md) |
| WEB-27 | 2026-12-24 | verified | [Advance payment prefill](countries/cz/income-tax/WEB-27-advance-payment-prefill.md) · [Source](https://www.cssz.gov.cz/web/cz/osvc-v-kostce) |
| WEB-28 | 2026-12-24 | product | [Deduction input limits](countries/cz/income-tax/WEB-28-deduction-input-limits.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p35ba) |
| WEB-29 | 2026-12-24 | verified | [Turnover threshold controls](countries/cz/vat/WEB-29-turnover-threshold-controls.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p6) |
| WEB-72 | 2026-12-24 | product | [Validation message grouping](shared/browser/WEB-72-validation-message-grouping.md) |
| WEB-87 | 2026-12-24 | product | [Advance labels and settlement data](shared/browser/WEB-87-advance-labels-and-settlement-data.md) |
| WEB-91 | 2026-12-24 | product | [Foreign price fallback in the inventory picker](shared/browser/WEB-91-foreign-price-fallback-in-the-inventory-picker.md) |

## Follow-up verification

24 December 2026. Each link leads to the current implementation, worked example, scope and executable checks. The [scenario audit](combination-audit.md) preserves the initial reproductions. Verification applies to the inputs and periods on the individual pages.

| ID | Date | Result | Evidence |
|---|---|---|---|
| ACT-22 | 2026-12-24 | product | [Invoice settlement after edits](shared/actions/ACT-22-invoice-settlement-after-edits.md) |
| ACT-23 | 2026-12-24 | product | [Expense settlement after edits](shared/actions/ACT-23-expense-settlement-after-edits.md) |
| ACT-39 | 2026-12-24 | product | [Report and export year choices](shared/actions/ACT-39-report-and-export-year-choices.md) |
| ACT-45 | 2026-12-24 | product | [VAT workbook zero handling](shared/actions/ACT-45-vat-workbook-zero-handling.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p100) |
| ACT-51 | 2026-12-24 | product | [VAT issue counts](countries/cz/vat/ACT-51-vat-issue-counts.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p73) |
| ACT-67 | 2026-12-24 | product | [MCP payment preview amount selection](shared/actions/ACT-67-mcp-payment-preview-amount-selection.md) |
| ACT-68 | 2026-12-24 | product | [MCP delivery timing preview](shared/actions/ACT-68-mcp-delivery-timing-preview.md) |
| ACT-69 | 2026-12-24 | product | [New expense date and quantity defaults](shared/actions/ACT-69-new-expense-date-and-quantity-defaults.md) |
| CZ-02 | 2026-12-24 | product | [VAT statement quarter grouping](countries/cz/vat/CZ-02-vat-statement-quarter-grouping.md) |
| DATE-01 | 2026-12-24 | product | [Document due dates](shared/schedules/DATE-01-document-due-dates.md) |
| DATE-03 | 2026-12-24 | product | [Invoice due and overdue days](shared/schedules/DATE-03-invoice-due-and-overdue-days.md) |
| DATE-14 | 2026-12-24 | product | [Recurrence interval and payment term bounds](shared/schedules/DATE-14-recurrence-interval-and-payment-term-bounds.md) |
| DOC-08 | 2026-12-24 | verified | [Exchange rate lookup](shared/documents/DOC-08-exchange-rate-lookup.md) · [Source](https://www.zakonyprolidi.cz/cs/1991-563#p24c) |
| DOC-09 | 2026-12-24 | verified | [Document exchange rate](shared/documents/DOC-09-document-exchange-rate.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p4) |
| DOC-10 | 2026-12-24 | product | [Billable and free lines](shared/documents/DOC-10-billable-and-free-lines.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p29) |
| DOC-11 | 2026-12-24 | verified | [VAT mode selection](shared/documents/DOC-11-vat-mode-selection.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p92a) |
| DOC-12 | 2026-12-24 | verified | [Cross-border zero-rate classification](shared/documents/DOC-12-cross-border-zero-rate-classification.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p64) |
| DOC-15 | 2026-12-24 | verified | Existing scope retained for [VAT groups and invoice totals](shared/documents/DOC-15-vat-groups-and-invoice-totals.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p37) |
| DOC-17 | 2026-12-24 | verified | Existing scope retained for [Self-assessed expense VAT](shared/documents/DOC-17-self-assessed-expense-vat.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p92a) |
| DOC-20 | 2026-12-24 | product | [Due and expiry dates](shared/documents/DOC-20-due-and-expiry-dates.md) · [Source](https://www.zakonyprolidi.cz/cs/2012-89#p1963) |
| DOC-21 | 2026-12-24 | verified | Existing scope retained for [Correction direction](shared/documents/DOC-21-correction-direction.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101) |
| DOC-22 | 2026-12-24 | product | [Cumulative corrections](shared/documents/DOC-22-cumulative-corrections.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p45) |
| DOC-23 | 2026-12-24 | verified | [Payment split across VAT rates](shared/payments/DOC-23-payment-split-across-vat-rates.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p20a) |
| DOC-24 | 2026-12-24 | verified | [Tax document for an advance payment](shared/payments/DOC-24-tax-document-for-an-advance-payment.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p20a) |
| DOC-25 | 2026-12-24 | product | [Unapplied proforma payments](shared/payments/DOC-25-unapplied-proforma-payments.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p20a) |
| DOC-26 | 2026-12-24 | verified | [VAT balance after advances](shared/payments/DOC-26-vat-balance-after-advances.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101) |
| DOC-27 | 2026-12-24 | verified | [Local settlement by VAT group](shared/payments/DOC-27-local-settlement-by-vat-group.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101) |
| DOC-28 | 2026-12-24 | product | [Payment defaults and direction](shared/payments/DOC-28-payment-defaults-and-direction.md) · [Source](https://www.zakonyprolidi.cz/cs/2012-89#p1930) |
| DOC-36 | 2026-12-24 | product | [Paid status determination](shared/payments/DOC-36-paid-status-determination.md) · [Source](https://www.zakonyprolidi.cz/cs/2012-89#p1908) |
| DOC-44 | 2026-12-24 | product | [Payment removal and remaining coverage](shared/payments/DOC-44-payment-removal-and-remaining-coverage.md) |
| DOC-45 | 2026-12-24 | product | [Clearing all booked payments](shared/payments/DOC-45-clearing-all-booked-payments.md) |
| DOC-46 | 2026-12-24 | product | [Payment account currency eligibility](shared/payments/DOC-46-payment-account-currency-eligibility.md) |
| DOC-48 | 2026-12-24 | product | [Document currency after payment](shared/documents/DOC-48-document-currency-after-payment.md) |
| DOC-49 | 2026-12-24 | verified | [Automatic final invoice date](shared/payments/DOC-49-automatic-final-invoice-date.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p21) |
| DOC-50 | 2026-12-24 | product | [Tax document eligibility per proforma payment](shared/payments/DOC-50-tax-document-eligibility-per-proforma-payment.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p20a) |
| DOC-51 | 2026-12-24 | product | [Advance tax document edit limit](shared/payments/DOC-51-advance-tax-document-edit-limit.md) |
| DOC-52 | 2026-12-24 | product | [Rechecking an untaxed advance](shared/payments/DOC-52-rechecking-an-untaxed-advance.md) |
| DOC-53 | 2026-12-24 | product | [Tax document settlement count](shared/payments/DOC-53-tax-document-settlement-count.md) |
| MOD-06 | 2026-12-24 | product | [Tax form boundaries](countries/cz/income-tax/MOD-06-tax-form-boundaries.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p15) |
| MOD-12 | 2026-12-24 | product | [Invoice payment and due flags](shared/models/MOD-12-invoice-payment-and-due-flags.md) |
| MOD-13 | 2026-12-24 | product | [Invoice tab membership](shared/models/MOD-13-invoice-tab-membership.md) |
| MOD-14 | 2026-12-24 | product | [Expense overdue state](shared/models/MOD-14-expense-overdue-state.md) |
| MOD-15 | 2026-12-24 | product | [Expense month window](shared/models/MOD-15-expense-month-window.md) |
| MOD-22 | 2026-12-24 | verified | Existing scope retained for [Czech expense percentage choices](countries/cz/income-tax/MOD-22-czech-expense-percentage-choices.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p7) |
| REP-01 | 2026-12-24 | product | [Report date and VAT basis](shared/reports/REP-01-report-date-and-vat-basis.md) |
| REP-02 | 2026-12-24 | product | [Invoiced income](shared/reports/REP-02-invoiced-income.md) |
| REP-03 | 2026-12-24 | verified | Existing scope retained for [Reportable expenses](shared/reports/REP-03-reportable-expenses.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p7b) |
| REP-04 | 2026-12-24 | verified | [Expenses after deductible VAT](shared/reports/REP-04-expenses-after-deductible-vat.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p72) |
| REP-05 | 2026-12-24 | verified | [Cash receipts and payments](shared/reports/REP-05-cash-receipts-and-payments.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p38) |
| REP-06 | 2026-12-24 | product | [VAT allocated to partial payments](shared/reports/REP-06-vat-allocated-to-partial-payments.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p20a) |
| REP-07 | 2026-12-24 | verified | [Linked payment tax source](shared/reports/REP-07-linked-payment-tax-source.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p20a) |
| REP-08 | 2026-12-24 | verified | Existing scope retained for [Paid cost after partial VAT deduction](shared/reports/REP-08-paid-cost-after-partial-vat-deduction.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p73) |
| REP-20 | 2026-12-24 | verified | [Annual VAT turnover source](countries/cz/vat/REP-20-annual-vat-turnover-source.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p6) |
| REP-21 | 2026-12-24 | verified | [VAT turnover by place of supply and eligibility](countries/cz/vat/REP-21-turnover-after-reverse-charge.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p4a) |
| REP-22 | 2026-12-24 | verified | Existing scope retained for [Turnover limit progress](countries/cz/vat/REP-22-turnover-limit-progress.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p6) |
| REP-47 | 2026-12-24 | verified | Existing scope retained for [Moving average acquisition cost](shared/inventory/REP-47-moving-average-acquisition-cost.md) · [Source](https://www.zakonyprolidi.cz/cs/1991-563#p25) |
| REP-62 | 2026-12-24 | product | [Monthly goal storage and precision](shared/reports/REP-62-monthly-goal-storage-and-precision.md) |
| SUP-03 | 2026-12-24 | product | [Pricing regime fallback](shared/services/SUP-03-pricing-regime-fallback.md) |
| SUP-32 | 2026-12-24 | product | [Current and annual estimate inputs](countries/cz/income-tax/SUP-32-current-and-annual-estimate-inputs.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p16b) |
| SUP-34 | 2026-12-24 | verified | Existing scope retained for [Percentage expense caps](countries/cz/income-tax/SUP-34-percentage-expense-caps.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p7) |
| SUP-37 | 2026-12-24 | product | [VAT filing issue priority](countries/cz/vat/SUP-37-vat-filing-issue-priority.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235#p73) |
| SUP-38 | 2026-12-24 | verified | Existing scope retained for [EU VAT grouping key](countries/cz/vat/SUP-38-eu-vat-grouping-key.md) · [Source](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHSHV) |
| SUP-39 | 2026-12-24 | verified | [Proportional purchase reporting](countries/cz/vat/SUP-39-proportional-purchase-reporting.md) · [Source](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHKH1) |
| SUP-40 | 2026-12-24 | partial | Existing scope retained for [EPO return presence flags](countries/cz/vat/SUP-40-epo-return-presence-flags.md) · [Source](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3) |
| SUP-41 | 2026-12-24 | verified | Existing scope retained for [EPO filer field limits](countries/cz/vat/SUP-41-epo-filer-field-limits.md) · [Source](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3) |
| SUP-44 | 2026-12-24 | product | [ISDOC foreign line recovery](countries/cz/isdoc/SUP-44-isdoc-foreign-line-recovery.md) · [Source](https://isdoc.cz/6.0.2/doc/isdoc.html) |
| SUP-45 | 2026-12-24 | verified | [ISDOC tax and unit defaults](countries/cz/isdoc/SUP-45-isdoc-tax-and-unit-defaults.md) · [Source](https://isdoc.cz/6.0.2/doc/isdoc.html) |
| SUP-47 | 2026-12-24 | verified | Existing scope retained for [ISDOC document identity](countries/cz/isdoc/SUP-47-isdoc-document-identity.md) · [Source](https://isdoc.cz/6.0.2/doc/isdoc.html) |
| SUP-51 | 2026-12-24 | verified | Existing scope retained for [ISDOC payment instructions](countries/cz/isdoc/SUP-51-isdoc-payment-instructions.md) · [Source](https://isdoc.cz/6.0.2/doc-en/isdoc-invoice-6_0_2_xsd) |
| SUP-53 | 2026-12-24 | product | [Adjacent payment aggregation](shared/services/SUP-53-adjacent-payment-aggregation.md) |
| TAX-01 | 2026-12-24 | product | [Income tax estimate period](countries/cz/income-tax/TAX-01-income-tax-estimate-period.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p16b) |
| TAX-02 | 2026-12-24 | verified | [Income and expense recognition](countries/cz/income-tax/TAX-02-income-and-expense-recognition.md) · [Source](https://www.zakonyprolidi.cz/cs/1991-563#p3) |
| TAX-03 | 2026-12-24 | verified | Existing scope retained for [Percentage expense allowance](countries/cz/income-tax/TAX-03-percentage-expense-allowance.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p7) |
| TAX-05 | 2026-12-24 | verified | Existing scope retained for [Gift deduction threshold](countries/cz/income-tax/TAX-05-gift-deduction-threshold.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p15) |
| TAX-06 | 2026-12-24 | verified | [Housing loan interest](countries/cz/income-tax/TAX-06-housing-loan-interest.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p15) |
| TAX-07 | 2026-12-24 | verified | [Retirement and care deductions](countries/cz/income-tax/TAX-07-retirement-and-care-deductions.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p15) |
| TAX-08 | 2026-12-24 | verified | Existing scope retained for [Taxable base rounding](countries/cz/income-tax/TAX-08-taxable-base-rounding.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p16) |
| TAX-16 | 2026-12-24 | verified | [Social insurance contribution](countries/cz/income-tax/TAX-16-social-insurance-contribution.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-589#p5b) |
| TAX-17 | 2026-12-24 | verified | [Health insurance contribution](countries/cz/income-tax/TAX-17-health-insurance-contribution.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-592#p2) |
| TAX-23 | 2026-12-24 | verified | [VAT filing document selection](countries/cz/vat/TAX-23-vat-filing-document-selection.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p73) |
| TAX-24 | 2026-12-24 | verified | [Monthly and quarterly VAT periods](countries/cz/vat/TAX-24-monthly-and-quarterly-vat-periods.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-25 | 2026-12-24 | verified | [VAT partner region](countries/cz/vat/TAX-25-vat-partner-region.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p7) |
| TAX-27 | 2026-12-24 | product | [VAT filing exclusions](countries/cz/vat/TAX-27-vat-filing-exclusions.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-28 | 2026-12-24 | verified | [Partial VAT deduction](countries/cz/vat/TAX-28-partial-vat-deduction.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p72) |
| TAX-29 | 2026-12-24 | verified | [Ordinary VAT sales](countries/cz/vat/TAX-29-ordinary-vat-sales.md) · [Source](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3) |
| TAX-30 | 2026-12-24 | verified | [Reverse-charge sales](countries/cz/vat/TAX-30-reverse-charge-sales.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-31 | 2026-12-24 | verified | [Reverse-charge purchases](countries/cz/vat/TAX-31-reverse-charge-purchases.md) · [Source](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3) |
| TAX-32 | 2026-12-24 | verified | [Input VAT return lines](countries/cz/vat/TAX-32-input-vat-return-lines.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p72) |
| TAX-33 | 2026-12-24 | partial | [VAT return line rounding](countries/cz/vat/TAX-33-vat-return-line-rounding.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-34 | 2026-12-24 | verified | [VAT payable or refundable](countries/cz/vat/TAX-34-vat-payable-or-refundable.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p84) |
| TAX-36 | 2026-12-24 | verified | [Reverse-charge control statement](countries/cz/vat/TAX-36-reverse-charge-control-statement.md) · [Source](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHKH1) |
| TAX-37 | 2026-12-24 | partial | [EU recapitulative statement](countries/cz/vat/TAX-37-eu-recapitulative-statement.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p102) |
| TAX-38 | 2026-12-24 | product | [VAT overview by rate](countries/cz/vat/TAX-38-vat-overview-by-rate.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-41 | 2026-12-24 | verified | Existing scope retained for [Advance settlement in local currency](countries/cz/currency/TAX-41-advance-settlement-in-local-currency.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101) |
| TAX-42 | 2026-12-24 | verified | [ISDOC exchange-rate units](countries/cz/isdoc/TAX-42-isdoc-exchange-rate-units.md) · [Source](https://isdoc.cz/6.0.2/doc-en/isdoc-invoice-6_0_2_xsd) |
| TAX-43 | 2026-12-24 | product | [ISDOC unit price reconstruction](countries/cz/isdoc/TAX-43-isdoc-unit-price-reconstruction.md) · [Source](https://isdoc.cz/6.0.2/doc-en/isdoc-invoice-6_0_2_xsd) |
| TAX-44 | 2026-12-24 | verified | [ISDOC advance allocation](countries/cz/isdoc/TAX-44-isdoc-advance-allocation.md) · [Source](https://isdoc.cz/6.0.2/doc/isdoc.html) |
| TAX-49 | 2026-12-24 | verified | [EET sale amount](countries/cz/eet/TAX-49-eet-sale-amount.md) · [Source](https://www.zakonyprolidi.cz/cs/2026-180#p16) |
| TAX-50 | 2026-12-24 | verified | [EET reversal amount](countries/cz/eet/TAX-50-eet-reversal-amount.md) · [Source](https://www.zakonyprolidi.cz/cs/2026-180#p8) |
| TAX-52 | 2026-12-24 | verified | Existing scope retained for [EET delivery attempts](countries/cz/eet/TAX-52-eet-delivery-attempts.md) · [Source](https://eet.gov.cz/assets/cs/cmsmedia/pro-vyvojare/EET_popis_rozhrani_v1.2b_EN.pdf#page=23) |
| TAX-56 | 2026-12-24 | verified | Existing scope retained for [EPO monetary field formatting](countries/cz/vat/TAX-56-epo-monetary-field-formatting.md) · [Source](https://www.zakonyprolidi.cz/cs/2004-235) |
| TAX-58 | 2026-12-24 | verified | [ISDOC credit note signs](countries/cz/isdoc/TAX-58-isdoc-credit-note-signs.md) · [Source](https://isdoc.cz/6.0.2/doc/isdoc.html) |
| TAX-64 | 2026-12-24 | verified | Existing scope retained for [ISDOC calendar date extraction](countries/cz/isdoc/TAX-64-isdoc-calendar-date-extraction.md) · [Source](https://isdoc.cz/6.0.2/doc-en/isdoc-invoice-6_0_2_xsd) |
| TAX-65 | 2026-12-24 | product | [ISDOC payment detail selection](countries/cz/isdoc/TAX-65-isdoc-payment-detail-selection.md) · [Source](https://isdoc.cz/6.0.2/doc-en/isdoc-invoice-6_0_2_xsd) |
| TAX-68 | 2026-12-24 | verified | Existing scope retained for [EPO date formatting](countries/cz/vat/TAX-68-epo-date-formatting.md) · [Source](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3) |
| WEB-02 | 2026-12-24 | product | [Payment amount equality](shared/browser/WEB-02-payment-amount-equality.md) |
| WEB-08 | 2026-12-24 | product | [VAT option matching](shared/browser/WEB-08-vat-option-matching.md) |
| WEB-09 | 2026-12-24 | product | [Rate precision by view](shared/browser/WEB-09-rate-precision-by-view.md) |
| WEB-15 | 2026-12-24 | product | [Tax and rounding visibility](shared/browser/WEB-15-tax-and-rounding-visibility.md) |
| WEB-16 | 2026-12-24 | product | [Remaining payment actions](shared/browser/WEB-16-remaining-payment-actions.md) |
| WEB-17 | 2026-12-24 | product | [Expense option count](shared/browser/WEB-17-expense-option-count.md) |
| WEB-23 | 2026-12-24 | product | [Month and quarter choices](shared/browser/WEB-23-month-and-quarter-choices.md) |
| WEB-24 | 2026-12-24 | product | [Payment term controls](shared/browser/WEB-24-payment-term-controls.md) |
| WEB-28 | 2026-12-24 | product | [Deduction input limits](countries/cz/income-tax/WEB-28-deduction-input-limits.md) · [Source](https://www.zakonyprolidi.cz/cs/1992-586#p35ba) |
| WEB-84 | 2026-12-24 | product | [Automatic rate date](shared/browser/WEB-84-automatic-rate-date.md) |
| WEB-87 | 2026-12-24 | product | [Advance labels and settlement data](shared/browser/WEB-87-advance-labels-and-settlement-data.md) |

## EU and Czech filing review

[Open questions and evidence](vat-audit.md#eu-and-czech-filing-review) · [37 EPO test-mode comparisons](vat-audit.md#epo-test-mode) · 24 December 2026

| ID | Date | Result | Evidence |
|---|---|---|---|
| SUP-40 | 2026-12-24 | partial | [Section C after rounding and standalone adjustments](countries/cz/vat/SUP-40-epo-return-presence-flags.md) · [Source](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3) |
| TAX-33 | 2026-12-24 | partial | [Signed ties after aggregation](countries/cz/vat/TAX-33-vat-return-line-rounding.md) · [Source](https://eur-lex.europa.eu/legal-content/EN/TXT/HTML/?uri=CELEX%3A62007CJ0302) |
| TAX-37 | 2026-12-24 | partial | [Notification period and statement review](countries/cz/vat/TAX-37-eu-recapitulative-statement.md) · [Source](https://eur-lex.europa.eu/legal-content/EN/TXT/?uri=CELEX:02006L0112-20250414) |

## Recapitulative statement row numbering

| ID | Date | Result | Evidence |
|---|---|---|---|
| TAX-37 | 2026-12-24 | partial | [Optional two-digit row number](countries/cz/vat/TAX-37-eu-recapitulative-statement.md#edge-cases) · [Source](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHSHV) |
| DOC-14 | 2026-12-24 | verified | [Signed 0.14 gross at 12% gives 0.02 VAT and 0.12 residual net under our tie rule](document-audit.md#confirmed-combinations) · [§ 37(b)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p37) |
| DOC-15 | 2026-12-24 | verified | [Gross VAT defaults to currency rounding and matches the invoice and ISDOC at 0.14](document-audit.md#confirmed-combinations) · [§ 37(b)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p37) |

## Report scope, contact balances and deal precision · 24 December 2026

| ID | Date | Result | Evidence |
|---|---|---|---|
| REP-03 | 2026-12-24 | product | [An expense marked non-deductible is excluded for CZ and included for DE and US](shared/reports/REP-03-reportable-expenses.md#tests) |
| REP-10 | 2026-12-24 | product | [Income of 800 in 2025 and 1,000.30 in 2026 gives a 2026 headline of 1,000.30 and a multi-year footer of 1,800.30](shared/reports/REP-10-rounded-report-rows-and-totals.md#tests) |
| REP-32 | 2026-12-24 | product | [Supplier rankings include 17.25 for DE and US and exclude the same flagged expense for CZ](shared/reports/REP-32-supplier-and-creditor-rankings.md#tests) |
| REP-33 | 2026-12-24 | product | [A credit of 30 reduces monthly and annual sales of 1,000 to 970](shared/reports/REP-33-contact-revenue-and-spending-history.md#tests) |
| REP-36 | 2026-12-24 | product | [Partial supplier payments and customer refunds remain separate from gross invoice balances](shared/reports/REP-36-contact-section-totals.md#tests) |
| REP-40 | 2026-12-24 | product | [Reject EUR 33.334, JPY 100.4 and a seven-place rate while preserving existing values](shared/reports/REP-40-deal-currency-conversion.md#tests) |
| WEB-21 | 2026-12-24 | product | [Quarterly and annual views preserve the selected year in the headline](shared/browser/WEB-21-report-period-navigation.md#tests) |
| DOC-25 | 2026-12-24 | product | [Reject cancellation, restore a legacy document and deduct 121 once](shared/payments/DOC-25-unapplied-proforma-payments.md) · [VAT Act § 37a](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p37a) |
| TAX-49 | 2026-12-24 | verified | [Report the 363 advance and 726 balance at separate instants](countries/cz/eet/TAX-49-eet-sale-amount.md) · [GFŘ p. 14](https://eet.gov.cz/assets/cs/cmsmedia/Metodicky_pokyn_EET_2-0_verze_1-0.pdf#page=14) |

## Mixed activity, invoice disclosures and dashboard availability

| ID | Date | Result | Evidence |
|---|---|---|---|
| TAX-01 | 2026-12-24 | product | [Keep verified years available](countries/cz/income-tax/TAX-01-income-tax-estimate-period.md) even when the current estimate is unavailable. |
| TAX-16 | 2026-12-24 | verified | [Mixed activity](countries/cz/income-tax/TAX-16-social-insurance-contribution.md) follows [ČSSZ rows 24–27](https://www.cssz.gov.cz/documents/20143/3378110/OSVC26%2BZad%C3%A1n%C3%AD%2Bpro%2Bprogram%C3%A1tory.pdf/06e942bc-e09d-486a-5e66-6af5525162f3#page=7). |
| TAX-37 | 2026-12-24 | partial | [Signed statement value](countries/cz/vat/TAX-37-eu-recapitulative-statement.md) tested at −200.50. Count and zero-group qualifications still apply. |
| TAX-70 | 2026-12-24 | verified | [Supply disclosures](countries/cz/vat/TAX-70-eu-invoice-notes.md) follow [VAT Act § 29](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p29). |
| WEB-53 | 2026-12-24 | unchanged | Cancelling stale requests leaves the catch-up interval unchanged. [Concurrent saves](../../tests/e2e/tests/live-accounts.spec.ts) |
| TAX-40 | 2026-12-24 | verified | [Converted gross and ISDOC line allocation](countries/cz/currency/TAX-40-invoice-conversion-into-local-currency.md) · [VAT Act § 37](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p37) |

## Follow-up source review on 24 December 2026

| ID | Date | Result | Evidence |
|---|---|---|---|
| DOC-55 | 2026-12-24 | product | [Remaining advance by VAT rate](shared/payments/DOC-55-remaining-advance-by-vat-rate.md) |
| REP-65 | 2026-12-24 | product | [Dashboard period keys](shared/reports/REP-65-dashboard-period-keys.md) |
| REP-64 | 2026-12-24 | product | [Unpaid invoice net amount](shared/reports/REP-64-unpaid-invoice-net-amount.md) |
| TAX-71 | 2026-12-24 | product | [Expense cost ceiling](countries/cz/income-tax/TAX-71-expense-cost-ceiling.md) |
| TAX-72 | 2026-12-24 | product | [Domestic turnover portion](countries/cz/vat/TAX-72-domestic-turnover-portion.md) |
| OPS-24 | 2026-12-24 | product | [Branding image size limit](shared/operations/OPS-24-branding-image-size-limit.md) |
| OPS-25 | 2026-12-24 | product | [Authenticator time window](shared/operations/OPS-25-authenticator-time-window.md) |
| OPS-26 | 2026-12-24 | product | [Recovery code inventory](shared/operations/OPS-26-recovery-code-inventory.md) |
| REP-23 | 2026-12-24 | product | [Round each unpaid net share in the reporting currency](shared/reports/REP-64-unpaid-invoice-net-amount.md) |
| REP-66 | 2026-12-24 | product | [Cash flow forecast intervals](shared/reports/REP-66-cash-flow-forecast-intervals.md) |
| DOC-23 | 2026-12-24 | unchanged | [Follow the extracted calculation and its caller](shared/payments/DOC-23-payment-split-across-vat-rates.md) |
| DOC-28 | 2026-12-24 | unchanged | [Follow the extracted calculation and its caller](shared/payments/DOC-28-payment-defaults-and-direction.md) |
| DOC-50 | 2026-12-24 | unchanged | [Follow the extracted calculation and its caller](shared/payments/DOC-50-tax-document-eligibility-per-proforma-payment.md) |
| DOC-49 | 2026-12-24 | unchanged | [Follow the extracted calculation and its caller](shared/payments/DOC-49-automatic-final-invoice-date.md) |
| DOC-24 | 2026-12-24 | unchanged | [Follow the extracted calculation and its caller](shared/payments/DOC-24-tax-document-for-an-advance-payment.md) |
| REP-24 | 2026-12-24 | unchanged | [Follow the extracted calculation and its caller](shared/reports/REP-24-unpaid-and-overdue-cards.md) |
| REP-27 | 2026-12-24 | unchanged | [Follow the extracted calculation and its caller](shared/reports/REP-27-scheduled-cash-flow-dates.md) |
| REP-25 | 2026-12-24 | unchanged | [Follow the extracted calculation and its caller](shared/reports/REP-25-account-balance-and-freshness.md) |
| REP-03 | 2026-12-24 | unchanged | [Follow the extracted calculation and its caller](shared/reports/REP-03-reportable-expenses.md) |
| REP-26 | 2026-12-24 | unchanged | [Follow the extracted calculation and its caller](shared/reports/REP-26-thirty-day-cash-flow-forecast.md) |
| REP-07 | 2026-12-24 | unchanged | [Follow the extracted calculation and its caller](shared/reports/REP-07-linked-payment-tax-source.md) |
| REP-20 | 2026-12-24 | unchanged | [Follow the extracted calculation and its caller](countries/cz/vat/REP-20-annual-vat-turnover-source.md) |

## Calculation and output trace on 24 December 2026

The review followed Go calls, SQL aggregates, browser expressions and printed fields. Source links establish where to inspect a rule. The two DPHKH1 discrepancies distinguish a generated aggregate from a substituted row index. Neither test submitted a filing.

| ID | Date | Result | Evidence |
|---|---|---|---|
| TAX-73 | 2026-12-24 | mismatch | [Control statement row numbering](countries/cz/vat/TAX-73-control-statement-row-numbering.md) · [Field specification](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHKH1) |
| TAX-74 | 2026-12-24 | mismatch | [Control statement aggregate amount width](countries/cz/vat/TAX-74-control-statement-aggregate-amount-width.md) · [Field specification](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHKH1) |
| TAX-75 | 2026-12-24 | verified | [Recapitulative statement row numbering](countries/cz/vat/TAX-75-recapitulative-statement-row-numbering.md) · [Field specification](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHSHV) |
| ACT-73 | 2026-12-24 | product | [MCP document number filters](shared/actions/ACT-73-mcp-document-number-filters.md) |
| ACT-74 | 2026-12-24 | product | [MCP contact query length](shared/actions/ACT-74-mcp-contact-query-length.md) |
| ACT-75 | 2026-12-24 | product | [Party identifier byte limit](shared/actions/ACT-75-party-identifier-byte-limit.md) |
| ACT-76 | 2026-12-24 | product | [Document address override limits](shared/actions/ACT-76-document-address-override-limits.md) |
| ACT-77 | 2026-12-24 | product | [Document line patch limits](shared/actions/ACT-77-document-line-patch-limits.md) |
| ACT-78 | 2026-12-24 | product | [Document email override limits](shared/actions/ACT-78-document-email-override-limits.md) |
| ACT-79 | 2026-12-24 | product | [Number series pattern length](shared/actions/ACT-79-number-series-pattern-length.md) |
| ACT-80 | 2026-12-24 | product | [Merged contact payment terms](shared/actions/ACT-80-merged-contact-payment-terms.md) |
| ACT-81 | 2026-12-24 | product | [Estimate line and exchange rate defaults](shared/actions/ACT-81-estimate-line-and-exchange-rate-defaults.md) |
| ACT-82 | 2026-12-24 | product | [MCP document source count](shared/actions/ACT-82-mcp-document-source-count.md) |
| UI-201 | 2026-12-24 | product | [Printed VAT currency columns](shared/browser/UI-201-printed-vat-currency-columns.md) |
| UI-202 | 2026-12-24 | product | [Printed settlement VAT table](shared/browser/UI-202-printed-settlement-vat-table.md) |
| UI-203 | 2026-12-24 | product | [Goal editor month matching](shared/browser/UI-203-goal-editor-month-matching.md) |
| UI-204 | 2026-12-24 | product | [Keyboard shortcut sequence timeout](shared/browser/UI-204-keyboard-shortcut-sequence-timeout.md) |
| UI-205 | 2026-12-24 | product | [Bank account icon palette](shared/browser/UI-205-bank-account-icon-palette.md) |
| UI-206 | 2026-12-24 | product | [Printed bank identifier selection](shared/browser/UI-206-printed-bank-identifier-selection.md) |
| UI-207 | 2026-12-24 | product | [Printed document date selection](shared/browser/UI-207-printed-document-date-selection.md) |
| UI-208 | 2026-12-24 | product | [Payment dialog balance visibility](shared/browser/UI-208-payment-dialog-balance-visibility.md) |
| UI-209 | 2026-12-24 | product | [Invoice rate emptiness](shared/browser/UI-209-invoice-rate-emptiness.md) |
| OPS-27 | 2026-12-24 | product | [MCP client quota](shared/operations/OPS-27-mcp-client-quota.md) |
| OPS-28 | 2026-12-24 | product | [MCP client metadata field limits](shared/operations/OPS-28-mcp-client-metadata-field-limits.md) |
| OPS-29 | 2026-12-24 | product | [Personal event page size](shared/operations/OPS-29-personal-event-page-size.md) |
| DOC-56 | 2026-12-24 | product | [Historical advance quantity split](shared/payments/DOC-56-historical-advance-quantity-split.md) |
| DOC-57 | 2026-12-24 | product | [Combined settlement line summary](shared/payments/DOC-57-combined-settlement-line-summary.md) |
| SQL-101 | 2026-12-24 | product | [Contact estimate counts and preview limits](shared/reports/SQL-101-contact-estimate-counts.md) |
| SQL-102 | 2026-12-24 | product | [Ledger grouping by calendar date](shared/reports/SQL-102-ledger-calendar-grouping.md) |
| SQL-103 | 2026-12-24 | product | [Overdue reminder history](shared/schedules/SQL-103-overdue-reminder-history.md) |
| SUP-60 | 2026-12-24 | verified | [RSS character ranges](shared/services/SUP-60-rss-character-ranges.md) · [Field specification](https://www.w3.org/TR/xml/#charsets) |
| WEB-09 | 2026-12-24 | product | [Distinguish invoice defaults from positive-only defaults](shared/browser/UI-209-invoice-rate-emptiness.md) |

## Expression review and corrections on 24 December 2026

The original scan identified 5,556 candidates across Go, SQL, browser code and templates. We grouped related expressions by function, checked repeated occurrences by file and line and recorded exclusions separately. The follow-up scan identified 5,483 candidates including 64 new or moved occurrences. A candidate can be part of a larger calculation or a display condition. These counts describe the scan scope and do not establish legal compliance or execution of every branch.

- [Control statement numbering](countries/cz/vat/TAX-73-control-statement-row-numbering.md) and [aggregate limits](countries/cz/vat/TAX-74-control-statement-aggregate-amount-width.md) now follow the XML field widths. The boundary checks used local schemas and synthetic documents.
- [Paid business cost](shared/reports/SQL-104-paid-business-cost.md) and [tag shares](shared/reports/REP-14-positive-tag-shares.md) round at the final scale. SQL still supplies ordered payment history.
- The server supplies [monthly prefill choices](countries/cz/income-tax/WEB-27-advance-payment-prefill.md), [annual options](countries/cz/income-tax/WEB-28-deduction-input-limits.md) and [turnover controls](countries/cz/vat/WEB-29-turnover-threshold-controls.md). Browser editors retain unsaved choices. Chart labels use the original amounts.

| ID | Date | Result | Evidence |
|---|---|---|---|
| TAX-73 | 2026-12-24 | verified | [Omit oversized optional ordinals](countries/cz/vat/TAX-73-control-statement-row-numbering.md) · [Field specification](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHKH1) |
| TAX-74 | 2026-12-24 | verified | [Reject amounts beyond the integer field width](countries/cz/vat/TAX-74-control-statement-aggregate-amount-width.md) · [Field specification](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHKH1) |
| TAX-75 | 2026-12-24 | verified | [Keep the two-digit limit after extracting the shared ordinal function](countries/cz/vat/TAX-75-recapitulative-statement-row-numbering.md) · [Field specification](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHSHV) |
| ACT-83 | 2026-12-24 | product | [Expression review of API credential name length](shared/actions/ACT-83-api-credential-name-length.md) |
| ACT-84 | 2026-12-24 | product | [Expression review of Bank and cash account text limits](shared/actions/ACT-84-bank-and-cash-account-text-limits.md) |
| ACT-85 | 2026-12-24 | product | [Expression review of Contact name and external ID lengths](shared/actions/ACT-85-contact-name-and-external-id-lengths.md) |
| ACT-86 | 2026-12-24 | product | [Expression review of CSV import file size](shared/actions/ACT-86-csv-import-file-size.md) |
| ACT-87 | 2026-12-24 | product | [Expression review of Contact and report preview sizes](shared/actions/ACT-87-contact-and-report-preview-sizes.md) |
| ACT-88 | 2026-12-24 | product | [Expression review of Registry lookup query size](shared/actions/ACT-88-registry-lookup-query-size.md) |
| ACT-89 | 2026-12-24 | product | [Expression review of Dashboard list and layout limits](shared/actions/ACT-89-dashboard-list-and-layout-limits.md) |
| ACT-90 | 2026-12-24 | product | [Expression review of Pipeline and stage limits](shared/actions/ACT-90-pipeline-and-stage-limits.md) |
| ACT-91 | 2026-12-24 | product | [Expression review of Deal and activity text limits](shared/actions/ACT-91-deal-and-activity-text-limits.md) |
| ACT-92 | 2026-12-24 | product | [Expression review of Document list filter limits](shared/actions/ACT-92-document-list-filter-limits.md) |
| ACT-93 | 2026-12-24 | product | [Expression review of Mail settings and template lengths](shared/actions/ACT-93-mail-settings-and-template-lengths.md) |
| ACT-94 | 2026-12-24 | product | [Expression review of Email and summary lock duration](shared/actions/ACT-94-email-and-summary-lock-duration.md) |
| ACT-95 | 2026-12-24 | product | [Expression review of Document tag limits](shared/actions/ACT-95-document-tag-limits.md) |
| ACT-96 | 2026-12-24 | product | [Expression review of Document and template form limits](shared/actions/ACT-96-document-and-template-form-limits.md) |
| ACT-97 | 2026-12-24 | product | [Expression review of Inbox structured reads and notes](shared/actions/ACT-97-inbox-structured-reads-and-notes.md) |
| ACT-98 | 2026-12-24 | product | [Expression review of Inventory item and movement form limits](shared/actions/ACT-98-inventory-item-and-movement-form-limits.md) |
| ACT-99 | 2026-12-24 | product | [Expression review of Notification change batch size](shared/actions/ACT-99-notification-change-batch-size.md) |
| ACT-100 | 2026-12-24 | product | [Expression review of Webhook settings and delivery history limits](shared/actions/ACT-100-webhook-settings-and-delivery-history-limits.md) |
| CZ-02 | 2026-12-24 | product | [Expression review of VAT statement quarter grouping](countries/cz/vat/CZ-02-vat-statement-quarter-grouping.md) |
| DOC-42 | 2026-12-24 | unchanged | [Expression review of Payment QR amount](shared/documents/DOC-42-payment-qr-amount.md) |
| MOD-06 | 2026-12-24 | product | [Expression review of Tax form boundaries](countries/cz/income-tax/MOD-06-tax-form-boundaries.md) |
| OPS-01 | 2026-12-24 | product | [Expression review of List page sizes](shared/operations/OPS-01-list-page-sizes.md) |
| OPS-04 | 2026-12-24 | product | [Expression review of Inbox upload limits](shared/operations/OPS-04-inbox-upload-limits.md) |
| OPS-28 | 2026-12-24 | product | [Expression review of MCP client metadata field limits](shared/operations/OPS-28-mcp-client-metadata-field-limits.md) |
| OPS-30 | 2026-12-24 | product | [Expression review of Account and profile name lengths](shared/operations/OPS-30-account-and-profile-name-lengths.md) |
| OPS-31 | 2026-12-24 | product | [Expression review of New password length](shared/operations/OPS-31-new-password-length.md) |
| OPS-32 | 2026-12-24 | product | [Expression review of Browser currency precision map](shared/operations/OPS-32-browser-currency-precision-map.md) |
| OPS-33 | 2026-12-24 | product | [Expression review of MCP expense line completeness](shared/operations/OPS-33-mcp-expense-line-completeness.md) |
| OPS-34 | 2026-12-24 | product | [Expression review of Contact picker result count](shared/operations/OPS-34-contact-picker-result-count.md) |
| OPS-35 | 2026-12-24 | product | [Expression review of Inventory search term bounds](shared/operations/OPS-35-inventory-search-term-bounds.md) |
| OPS-36 | 2026-12-24 | product | [Expression review of Session list page size](shared/operations/OPS-36-session-list-page-size.md) |
| OPS-37 | 2026-12-24 | product | [Expression review of MCP token and revocation body limits](shared/operations/OPS-37-mcp-token-and-revocation-body-limits.md) |
| OPS-38 | 2026-12-24 | product | [Expression review of Worksheet title length](shared/operations/OPS-38-worksheet-title-length.md) |
| REP-03 | 2026-12-24 | unchanged | [Expression review of Reportable expenses](shared/reports/REP-03-reportable-expenses.md) |
| REP-08 | 2026-12-24 | unchanged | [Expression review of Paid cost after partial VAT deduction](shared/reports/REP-08-paid-cost-after-partial-vat-deduction.md) |
| REP-14 | 2026-12-24 | product | [Expression review of Positive tag shares](shared/reports/REP-14-positive-tag-shares.md) |
| REP-67 | 2026-12-24 | product | [Expression review of Current report period number](shared/reports/REP-67-current-report-period-number.md) |
| SQL-104 | 2026-12-24 | product | [Expression review of Paid business cost](shared/reports/SQL-104-paid-business-cost.md) |
| SUP-36 | 2026-12-24 | unchanged | [Expression review of Social advance prefill periods](countries/cz/income-tax/SUP-36-social-advance-prefill-periods.md) |
| SUP-54 | 2026-12-24 | unchanged | [Expression review of Tag and document order](shared/services/SUP-54-tag-and-document-order.md) |
| SUP-61 | 2026-12-24 | product | [Expression review of Payment QR module runs](shared/services/SUP-61-qr-module-runs.md) |
| TAX-33 | 2026-12-24 | unchanged | [Expression review of VAT return line rounding](countries/cz/vat/TAX-33-vat-return-line-rounding.md) |
| TAX-34 | 2026-12-24 | unchanged | [Expression review of VAT payable or refundable](countries/cz/vat/TAX-34-vat-payable-or-refundable.md) |
| TAX-76 | 2026-12-24 | verified | [Expression review of Annual VAT deduction settlement](countries/cz/vat/TAX-76-annual-vat-settlement.md) · [Line 53 instructions](https://financnisprava.gov.cz/assets/tiskopisy/5412_22.pdf#page=4) |
| UI-02 | 2026-12-24 | product | [Expression review of Goal percentage input](shared/display/UI-02-goal-percentage-input.md) |
| UI-210 | 2026-12-24 | product | [Expression review of Contact payment delay label](shared/browser/UI-210-contact-payment-delay-label.md) |
| UI-211 | 2026-12-24 | product | [Expression review of Invoice due countdown](shared/browser/UI-211-invoice-due-countdown.md) |
| UI-212 | 2026-12-24 | product | [Expression review of Dashboard bucket navigation](shared/browser/UI-212-dashboard-bucket-navigation.md) |
| WEB-06 | 2026-12-24 | unchanged | [Expression review of Invalid line editors](shared/browser/WEB-06-invalid-line-editors.md) |
| WEB-08 | 2026-12-24 | product | [Expression review of VAT option matching](shared/browser/WEB-08-vat-option-matching.md) |
| WEB-11 | 2026-12-24 | unchanged | [Expression review of Inventory quantity checks](shared/browser/WEB-11-inventory-quantity-checks.md) |
| WEB-14 | 2026-12-24 | unchanged | [Expression review of Invoice line detail](shared/browser/WEB-14-invoice-line-detail.md) |
| WEB-15 | 2026-12-24 | unchanged | [Expression review of Tax and rounding visibility](shared/browser/WEB-15-tax-and-rounding-visibility.md) |
| WEB-16 | 2026-12-24 | unchanged | [Expression review of Remaining payment actions](shared/browser/WEB-16-remaining-payment-actions.md) |
| WEB-27 | 2026-12-24 | unchanged | [Expression review of Advance payment prefill](countries/cz/income-tax/WEB-27-advance-payment-prefill.md) |
| WEB-31 | 2026-12-24 | unchanged | [Expression review of Income axis bounds](shared/browser/WEB-31-income-axis-bounds.md) |
| WEB-34 | 2026-12-24 | product | [Expression review of Plan chart scaling](shared/browser/WEB-34-plan-chart-scaling.md) |
| WEB-35 | 2026-12-24 | unchanged | [Expression review of Pie sectors and highlight](shared/browser/WEB-35-pie-sectors-and-highlight.md) |
| WEB-37 | 2026-12-24 | unchanged | [Expression review of Dashboard zero states](shared/browser/WEB-37-dashboard-zero-states.md) |
| ACT-10 | 2026-12-24 | product | [Expression review of Next tag color](shared/actions/ACT-10-next-tag-color.md) |
| REP-20 | 2026-12-24 | unchanged | [Expression review of Annual VAT turnover source](countries/cz/vat/REP-20-annual-vat-turnover-source.md) |
| REP-21 | 2026-12-24 | unchanged | [Expression review of VAT turnover by place of supply and eligibility](countries/cz/vat/REP-21-turnover-after-reverse-charge.md) |
| TAX-19 | 2026-12-24 | unchanged | [Expression review of EET OFF surcharge](countries/cz/income-tax/TAX-19-eet-off-surcharge.md) |
| TAX-28 | 2026-12-24 | unchanged | [Expression review of Partial VAT deduction](countries/cz/vat/TAX-28-partial-vat-deduction.md) |
| WEB-28 | 2026-12-24 | unchanged | [Expression review of Deduction input limits](countries/cz/income-tax/WEB-28-deduction-input-limits.md) |
| WEB-29 | 2026-12-24 | unchanged | [Expression review of Turnover threshold controls](countries/cz/vat/WEB-29-turnover-threshold-controls.md) |

## Payment allocation and regression checks, 24 December 2026

| ID | Date | Result | Evidence |
|---|---|---|---|
| DOC-23 | 2026-12-24 | verified | [Two cents across four rates and subsequent receipts](shared/payments/DOC-23-payment-split-across-vat-rates.md#tests) · [GFŘ, page 5](https://financnisprava.gov.cz/assets/cs/prilohy/d-seznam-dani/Informace_GFR_k_20a.pdf#page=5) · [VAT Act § 36(2)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p36) |
| DOC-18 | 2026-12-24 | unchanged | [Discount allocation](../../support/tax/documents/allocations.go#L87) follows the edited function. |
| DOC-26 | 2026-12-24 | unchanged | [Deductions](../../support/tax/documents/allocations.go#L116) still use the same balances. |
| DOC-37 | 2026-12-24 | unchanged | [Covering payment](../../support/tax/documents/allocations.go#L157) retains the completion test. |
| DOC-05 | 2026-12-24 | product | [Combine capped shares before rounding](../../support/tax/decimal/proportion_test.go) |
| TAX-03 | 2026-12-24 | verified | [Annual ceilings and fractional shares](countries/cz/income-tax/TAX-03-percentage-expense-allowance.md#tests) · [Financial Administration guidance](https://financnisprava.gov.cz/cs/dane/dane/dan-z-prijmu/fyzicke-osoby/podnikatel-osvc) |

## Germany on 24 December 2026

The [German review](de.md) separates statutory checks from format and product decisions. The core GOBL version stays at v0.513.0. The German converter is gobl.de.xinvoice v0.0.13. Local tests check generated fields, validation errors and import round trips. They do not prove acceptance by a specific customer or government portal.

| ID | Date | Result | Evidence |
|---|---|---|---|
| DE-01 | 2026-12-24 | verified | [German seller tax identifiers](countries/de/invoices/DE-01-german-seller-tax-identifiers.md) · [Test](../../tests/feature/einvoices_test.go) · [Source](https://www.gesetze-im-internet.de/ustg_1980/__14.html) |
| DE-02 | 2026-12-24 | product | [Issue warning and export refusal](countries/de/invoices/DE-02-issue-warning-and-export-refusal.md) · [Test](../../tests/feature/einvoices_test.go) |
| DE-03 | 2026-12-24 | product | [Small business status selection](countries/de/invoices/DE-03-small-business-status-selection.md) · [Test](../../tests/feature/accounts_test.go) |
| DE-04 | 2026-12-24 | verified | [Small business invoice exemption](countries/de/invoices/DE-04-small-business-invoice-exemption.md) · [Test](../../support/documents/page_test.go) · [Source](https://www.gesetze-im-internet.de/ustg_1980/__19.html) |
| DE-05 | 2026-12-24 | product | [Low value invoice warnings](countries/de/invoices/DE-05-low-value-invoice-warnings.md) · [Test](../../tests/feature/einvoices_test.go) |
| DE-06 | 2026-12-24 | verified | [German standard VAT in structured invoices](countries/de/einvoicing/DE-06-german-standard-vat-in-structured-invoices.md) · [Test](../../support/tax/countries/de/xinvoice/xinvoice_test.go) · [Source](https://www.gesetze-im-internet.de/ustg_1980/__12.html) |
| DE-07 | 2026-12-24 | verified | [XRechnung buyer reference](countries/de/einvoicing/DE-07-xrechnung-buyer-reference.md) · [Test](../../support/tax/countries/de/xinvoice/xinvoice_test.go) · [Source](https://xeinkauf.de/app/uploads/2024/07/XRechnung-v3.0.2.pdf#page=92) |
| DE-08 | 2026-12-24 | product | [Electronic delivery date and receiver](countries/de/einvoicing/DE-08-electronic-delivery-date-and-receiver.md) · [Test](../../support/tax/countries/de/xinvoice/xinvoice_test.go) |
| DE-09 | 2026-12-24 | product | [Electronic address and contact completion](countries/de/einvoicing/DE-09-electronic-address-and-contact-completion.md) · [Test](../../tests/feature/einvoices_test.go) |
| DE-10 | 2026-12-24 | product | [ZUGFeRD PDF release gate](countries/de/einvoicing/DE-10-zugferd-pdf-release-gate.md) · [Test](../../tests/feature/einvoices_test.go) |
| DE-11 | 2026-12-24 | product | [Public invoice format availability](countries/de/einvoicing/DE-11-public-invoice-format-availability.md) · [Test](../../tests/feature/einvoices_test.go) |
| DE-12 | 2026-12-24 | product | [XRechnung archive counts](countries/de/einvoicing/DE-12-xrechnung-archive-counts.md) · [Test](../../tests/feature/einvoices_test.go) |
| DE-13 | 2026-12-24 | product | [Hybrid invoice attachment limits](countries/de/einvoicing/DE-13-hybrid-invoice-attachment-limits.md) · [Test](../../support/tax/countries/de/xinvoice/compressed_test.go) |
| DE-14 | 2026-12-24 | product | [Received currency and control totals](countries/de/einvoicing/DE-14-received-currency-and-control-totals.md) · [Test](../../support/tax/countries/de/xinvoice/xinvoice_test.go) |
| DE-15 | 2026-12-24 | product | [Received line quantities and rates](countries/de/einvoicing/DE-15-received-line-quantities-and-rates.md) · [Test](../../support/tax/countries/de/xinvoice/xinvoice_test.go) |
| DE-16 | 2026-12-24 | product | [Received references dates and payment instructions](countries/de/einvoicing/DE-16-received-references-dates-and-payment-instructions.md) · [Test](../../support/tax/countries/de/xinvoice/xinvoice_test.go) |
| DE-17 | 2026-12-24 | product | [Received supplier identity](countries/de/einvoicing/DE-17-received-supplier-identity.md) · [Test](../../support/tax/countries/de/xinvoice/xinvoice_test.go) |
| DE-18 | 2026-12-24 | product | [Payment and issuance warnings](countries/de/invoices/DE-18-payment-and-issuance-warnings.md) · [Test](../../tests/e2e/tests/company-country.spec.ts) |
| DE-19 | 2026-12-24 | product | [Recurring invoice validation](countries/de/invoices/DE-19-recurring-invoice-validation.md) · [Test](../../tests/feature/einvoices_test.go) |
| DE-20 | 2026-12-24 | verified | [Domestic VAT rates](countries/de/vat/DE-20-domestic-vat-rates.md) · [Test](../../support/documents/german_vat_test.go) · [Source](https://www.gesetze-im-internet.de/ustg_1980/__12.html) |
| DE-21 | 2026-12-24 | verified | [VAT cent rounding](countries/de/vat/DE-21-vat-cent-rounding.md) · [Test](../../support/documents/german_vat_test.go) · [Source](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Umsatzsteuer/Umsatzsteuer-Anwendungserlass/Umsatzsteuer-Anwendungserlass-31-12-2025.pdf?__blob=publicationFile&v=3#page=577) |
| DE-22 | 2026-12-24 | partial | [Intra-community goods treatment](countries/de/vat/DE-22-intra-community-goods-treatment.md) · [Test](../../support/documents/german_vat_test.go) · [Source](https://www.gesetze-im-internet.de/ustg_1980/__4.html) |
| DE-23 | 2026-12-24 | partial | [Export goods treatment](countries/de/vat/DE-23-export-goods-treatment.md) · [Test](../../support/documents/german_vat_test.go) · [Source](https://www.gesetze-im-internet.de/ustg_1980/__4.html) |
| DE-24 | 2026-12-24 | partial | [Reverse charge precedence](countries/de/vat/DE-24-reverse-charge-precedence.md) · [Test](../../support/documents/german_vat_test.go) · [Source](https://www.gesetze-im-internet.de/ustg_1980/__3a.html) |
| DOC-12 | 2026-12-24 | verified | [Explicit goods selection with unchanged Czech scope](shared/documents/DOC-12-cross-border-zero-rate-classification.md) · [Test](../../support/documents/gobl_test.go) · [Source](https://www.gesetze-im-internet.de/ustg_1980/__6.html) |
| WEB-02 | 2026-12-24 | product | [Payment amount equality](shared/browser/WEB-02-payment-amount-equality.md) · [Test](../../tests/e2e/tests/company-country.spec.ts) |
| DE-25 | 2026-12-24 | partial | [Foreign currency VAT](countries/de/vat/DE-25-foreign-currency-vat.md) · [Two converted bands](../../tests/feature/international_documents_test.go) · [UStG § 16(6)](https://www.gesetze-im-internet.de/ustg_1980/__16.html) |

## Correction checks on 26 December 2026

| ID | Date | Result | Evidence |
|---|---|---|---|
| DOC-43 | 2026-12-26 | product | [Credit sign at zero gross](shared/documents/DOC-43-electronic-invoice-preparation.md) · [EUR 12 net and −12 VAT after import](../../support/documents/german_completeness_test.go) |
| DE-26 | 2026-12-26 | product | [German corrections](countries/de/einvoicing/DE-26-german-correction-direction.md) · [Original number and date after attempted edits](../../tests/feature/german_completeness_test.go) · [Mixed rates](../../support/documents/german_completeness_test.go) |

## German cross-border and currency review on 24 December 2026

| ID | Date | Result | Evidence |
|---|---|---|---|
| DE-08 | 2026-12-24 | product | [Delivery without an assumed destination](countries/de/einvoicing/DE-08-electronic-delivery-date-and-receiver.md) · [Test](../../support/documents/german_export_test.go) · [UStG § 14](https://www.gesetze-im-internet.de/ustg_1980/__14.html) |
| DE-22 | 2026-12-24 | verified | [EU and Northern Ireland goods](countries/de/vat/DE-22-intra-community-goods-treatment.md) · [Test](../../tests/feature/german_eu_test.go) · [UStG § 6a](https://www.gesetze-im-internet.de/ustg_1980/__6a.html) |
| DE-23 | 2026-12-24 | verified | [Export independent of billing country](countries/de/vat/DE-23-export-goods-treatment.md) · [Test](../../tests/feature/german_export_test.go) · [UStG § 6](https://www.gesetze-im-internet.de/ustg_1980/__6.html) |
| DE-24 | 2026-12-24 | verified | [Dual VAT IDs and recipient liability](countries/de/vat/DE-24-reverse-charge-precedence.md) · [Test](../../tests/feature/german_reverse_test.go) · [UStG § 14a](https://www.gesetze-im-internet.de/ustg_1980/__14a.html) |
| DE-25 | 2026-12-24 | verified | [Monthly BMF conversion and stored rate](countries/de/vat/DE-25-foreign-currency-vat.md) · [Test](../../tests/feature/german_rates_test.go) · [UStG § 16](https://www.gesetze-im-internet.de/ustg_1980/__16.html) |
| DOC-12 | 2026-12-24 | verified | [Country-specific goods declarations](shared/documents/DOC-12-cross-border-zero-rate-classification.md) · [Test](../../support/documents/german_vat_test.go) · [UStG § 6](https://www.gesetze-im-internet.de/ustg_1980/__6.html) |
| DE-23 | 2026-12-24 | verified | [Both exemption notices on a mixed invoice](countries/de/vat/DE-23-export-goods-treatment.md) · [Print order](../../support/documents/german_vat_test.go) · [UStG § 14(4)](https://www.gesetze-im-internet.de/ustg_1980/__14.html) |
| DE-05 | 2026-12-24 | product | [Low value invoice warnings](countries/de/invoices/DE-05-low-value-invoice-warnings.md) · [Test](../../support/documents/german_completeness_test.go#L125) |
| DE-07 | 2026-12-24 | verified | [XRechnung buyer reference](countries/de/einvoicing/DE-07-xrechnung-buyer-reference.md) · [Test](../../support/documents/german_completeness_test.go#L159) · [ERechV § 5](https://www.gesetze-im-internet.de/erechv/__5.html) |
| DE-08 | 2026-12-24 | product | [Electronic delivery date and receiver](countries/de/einvoicing/DE-08-electronic-delivery-date-and-receiver.md) · [Test](../../support/documents/german_completeness_test.go) |
| DE-14 | 2026-12-24 | product | [Received currency and control totals](countries/de/einvoicing/DE-14-received-currency-and-control-totals.md) · [Test](../../support/documents/german_completeness_test.go) |
| DE-15 | 2026-12-24 | product | [Received line quantities and rates](countries/de/einvoicing/DE-15-received-line-quantities-and-rates.md) · [Test](../../support/documents/german_completeness_test.go) |
| DE-16 | 2026-12-24 | product | [Received references dates and payment instructions](countries/de/einvoicing/DE-16-received-references-dates-and-payment-instructions.md) · [Test](../../support/documents/german_completeness_test.go) |
| DE-22 | 2026-12-24 | verified | [Intra-community goods treatment](countries/de/vat/DE-22-intra-community-goods-treatment.md) · [Test](../../support/documents/german_completeness_test.go) · [BR-IC-12](https://docs.peppol.eu/poac/eu/pint-eu/trn-invoice/rule/BR-IC-12/) |
| DE-23 | 2026-12-24 | verified | [Export goods treatment](countries/de/vat/DE-23-export-goods-treatment.md) · [Test](../../support/documents/german_completeness_test.go) · [BR-IC-12](https://docs.peppol.eu/poac/eu/pint-eu/trn-invoice/rule/BR-IC-12/) |
| DE-26 | 2026-12-24 | product | [German correction direction](countries/de/einvoicing/DE-26-german-correction-direction.md) · [Test](../../tests/feature/german_completeness_test.go) |
| DE-27 | 2026-12-26 | product | [Invoice email attachments](countries/de/einvoicing/DE-27-invoice-email-attachments.md) · [Test](../../tests/feature/email_formats_test.go) · [Approval and sender checks](../../tests/feature/mcp_email_test.go) |
| DE-28 | 2026-12-24 | product | [Document archive and history](countries/de/einvoicing/DE-28-document-archive.md) · [Test](../../tests/feature/german_archive_test.go) |
| DE-29 | 2026-12-24 | product | [Invoice retention window](countries/de/einvoicing/DE-29-invoice-retention-window.md) · [Test](../../tests/feature/german_archive_test.go) |
| DE-30 | 2026-12-27 | verified | [Ordinary PDF delivery](countries/de/einvoicing/DE-30-ordinary-pdf-delivery.md) · [Boundary cases](../../support/tax/countries/de/ordinary_pdf_test.go) · [Delivery](../../tests/feature/german_delivery_test.go) · [Consent and federal routing after SMTP refusal](../../tests/feature/email_formats_test.go) on #72 over `66503108` · [UStG § 27(38)](https://www.gesetze-im-internet.de/ustg_1980/__27.html) |
| DE-31 | 2026-12-27 | verified | [Federal routing](countries/de/einvoicing/DE-31-federal-invoice-routing.md) · [Federal export](../../tests/feature/einvoices_test.go) on #72 over `66503108`. Five invalid component lengths passed the checksum at `547436dd`. The updated check rejects them before archival and preserves all five valid lengths in BT-10. [ERechV § 5](https://www.gesetze-im-internet.de/erechv/__5.html) |
| DE-32 | 2026-12-27 | product | [OZG-RE email submission](countries/de/einvoicing/DE-32-ozg-re-email.md) · [Delivery and recovery](../../tests/feature/ozg_re_delivery_test.go) and [confirmation from a stale invoice page](../../tests/e2e/tests/ozg-re.spec.ts) on #76 over `8c1ca5c7`. Local SMTP only. Registered portal acceptance remains unverified. · [Email channel](https://e-rechnung-bund.de/ubertragungskanale/e-mail/) |
| DATE-08 | 2026-12-25 | product | [Federal reminder eligibility](../../tests/feature/german_delivery_test.go) · [Sent count during retries](../../tests/feature/email_retries_test.go) |
| DE-28 | 2026-12-25 | product | [Refuse stale and missing archive company IDs before streaming](../../tests/feature/german_archive_test.go) |
| DE-25 | 2026-12-27 | verified | #77 over `323f1cb6`. [Ordinary accrual VAT and advances](countries/de/vat/DE-25-foreign-currency-vat.md) under [§ 16(6)](https://www.gesetze-im-internet.de/ustg_1980/__16.html). [Supply dates, half cents and payments](../../tests/feature/german_rates_test.go) · [Advance and fixed rate](../../tests/feature/company_currency_test.go). Cash accounting and authorisation of overrides remain outside this scope. |
| DE-36 | 2026-12-27 | product | #77 over `323f1cb6`. Compared all 319 January–November observations and 11 letter dates with the [BMF table](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Umsatzsteuer/Umsatzsteuer-Umrechnungskurse/2026-12-01-umsatzsteuer-umrechnungskurse-2026.pdf?__blob=publicationFile&v=2#page=3). The initial branch exposed January on 1 February before the 2 February letter. [Availability tests](../../support/tax/countries/de/monthly_rates_test.go) cover both sides of each date. December is blank. |
| DE-41 | 2026-12-27 | product | #78 over `cd788c20`. [German IBAN lookup](countries/de/banking/DE-41-bank-directory.md). All 3,503 rows matched the [Bundesbank CSV](https://www.bundesbank.de/resource/blob/926192/f59abcdcf30c13019223134473b74fe8/472B63F073F071307366337C94F8C870/blz-aktuell-csv-data.csv) after filtering. [Both forms](../../tests/feature/banking_test.go) originally suggested the bank before 7 December 2026 and after 7 March 2027. Verify both boundaries and retain manual entry. |
| DE-40 | 2026-12-27 | product | [International references and legacy CSV overlap](countries/de/banking/DE-40-payment-reference.md) |
| DE-42 | 2026-12-27 | product | [CAMT.053 booked entries and ambiguous references](countries/de/banking/DE-42-camt-053.md) · [Regression](../../support/statements/electronic_test.go) |
| DE-43 | 2026-12-27 | product | [MT940 balances and bank IDs](countries/de/banking/DE-43-mt940.md) |
| BANK-06 | 2026-12-27 | product | [Statement identity and import counts](shared/banking/BANK-06-statement-import-counts.md) |
| DOC-08 | 2026-12-27 | unchanged | [Provider isolation](../../tests/feature/document_rates_test.go) keeps company rates first. The issuer supplies daily or monthly quotes. A flag alone cannot select another issuer’s table. |
| DOC-09 | 2026-12-27 | unchanged | [Invoice date changes](../../tests/feature/document_rates_test.go) preserve manual and fixed rate precedence and refresh the quote when the tax date changes for an issuer with a provider. |
| DE-25 | 2026-12-27 | unchanged | [German invoice totals](../../tests/feature/german_rates_test.go) still use the same published reciprocal and precision. The provider now checks the local currency. |
| DE-36 | 2026-12-27 | unchanged | [Publication tests](../../support/tax/countries/de/monthly_rates_test.go) exercise the same ledger and release dates through the German provider. |
| BANK-08 | 2026-12-27 | product | [Unique references and automatic payment pairing](shared/banking/BANK-08-unique-automatic-payment-pairing.md) · [Regression](../../support/statements/electronic_test.go) |
| SUP-16 | 2026-12-27 | product | [Stop ambiguous historical CSV overlaps regardless of row order](shared/services/SUP-16-csv-movement-identity.md) |
| DE-42 | 2026-12-27 | product | #79 over `ab7a96ff`. [Regression cases](../../support/statements/reconciliation_test.go) reproduced a partial batch receiving a single invoice reference, conflicting amounts, invalid dates and ignored balance discrepancies. [ISO entry groups](https://www.iso20022.org/message/mdr/12666/download/111#page=190). Parser only. Database replay and matching follow in #83. |
| DE-43 | 2026-12-27 | product | #79 over `ab7a96ff`. [MT940 tests](../../support/statements/reconciliation_test.go) cover field 86 continuations, reversal identity, invalid dates and excessive precision. [Bank format](https://www.raiffeisen.at/resources/noew/elba-business/unterlagen/Dokumentation%20MT940.pdf#page=12). Single statement only. |
| DE-42 | 2026-12-27 | product | Review of `db90f06a` exposed loss of a foreign transaction ID when matching was suppressed. Keep the sole transaction ID across corrections. [Regression](../../support/statements/reconciliation_test.go) |
| DE-43 | 2026-12-27 | product | Review of `db90f06a` exposed ignored supplementary lines in field 61 and cheque numbers used as invoice references. [Regression](../../support/statements/reconciliation_test.go) |
| DE-42 | 2026-12-27 | product | Review of `c025e3d6` found collisions across different entry references and payment matching despite entry-level aggregate amounts. [Single entries and batches](../../support/statements/reconciliation_test.go) now exercise both levels of identity and amount data. |
| DE-42 | 2026-12-27 | product | Review of `e9c9ff51` showed that a [return without a reversal flag](../../support/statements/reconciliation_test.go) exposed the original invoice reference for matching. Preserve the reason and transaction ID and require manual reconciliation. |
| DE-42 | 2026-12-27 | product | Review of `a2890a16` found incomplete checks on original transaction amounts. [Check all five types](../../support/statements/reconciliation_test.go) independently of the transaction ID. |
| DE-43 | 2026-12-27 | product | Review of `a2890a16` found the value date used when the entry date was absent. [Closing date regression](../../support/statements/reconciliation_test.go) checks the year and replay identity across New Year. |
| DE-42 | 2026-12-27 | product | Review of `cd199d15` exposed loss of a sole transaction ID for explicit one-item batches. [Compare corrected amounts with one, multiple and unknown counts](../../support/statements/reconciliation_test.go). |
| DE-42 | 2026-12-27 | product | Review of `53afe26e` found collisions between different clearing references. [Single and batch cases](../../support/statements/reconciliation_test.go) cover supplemental references without creating payment keys. |
| DE-42 | 2026-12-27 | product | Review of `45e7964b` found a return identified only by RRTN could match a sale. [Tests](../../support/statements/reconciliation_test.go) cover transaction and entry bank codes, both transfer directions and unsupported codes. |
| DE-42 | 2026-12-27 | product | Review of `368ef748` exposed invoice matching despite charges and loss of distinct receipt details. [Supplementary field regressions](../../support/statements/reconciliation_test.go) cover transaction and entry amounts, standalone and batch notes. |
| DE-42 | 2026-12-27 | product | Review of `34868f22` found missing creditor details on returned transfers. [Return and reversal tests](../../support/statements/reconciliation_test.go) distinguish otherwise identical credits by original creditor IBAN without matching an invoice. |
| DE-42 | 2026-12-27 | product | Review of `96bab670` reproduced collisions between statements with the same entry number. [Regression](../../support/statements/reconciliation_test.go) checks local numbering and overlapping transactions. |
| DE-42 | 2026-12-27 | product | Review of `99b3e0c5` reproduced a collision when the return carried the original UETR. [Regression](../../support/statements/reconciliation_test.go) checks distinct original and return identities and stable replays. |
| DE-42/43 | 2026-12-27 | product | Review of `2ef7888e` reproduced matching of order references and ambiguous SEPA control numbers. [Tests](../../support/statements/reconciliation_test.go) cover proprietary types, PUOR, SCOR and competing MT940 information. |
| DE-43 | 2026-12-27 | product | Review of `723b92cd` found a November value date moved a January correction back one year. [Period tests](../../support/statements/electronic_test.go) cover backdating, ambiguity and reversed periods. |
| DE-42/43 | 2026-12-27 | product | Review of `7ce0ba0f` reproduced collisions between same-day credits with distinct value dates. [Fallback identity](../../support/statements/reconciliation_test.go) preserves the MT940 value date and CAMT booking timestamp without altering the accounting date. |
| DE-42 | 2026-12-27 | product | Round one on `203bda78` passed. Round two found repeated sender IDs with distinct UETRs. [Regression](../../support/statements/reconciliation_test.go) checks the global reference takes precedence. |
| DE-42 | 2026-12-27 | product | Round one on `7bd163a6` passed. Round two identified refunds with matching invoice numbers. [Refund regression](../../support/statements/reconciliation_test.go) checks the purpose and reference remain available for manual review. |
| DE-42 | 2026-12-27 | product | Review of `66ab44ac` found collisions between banks reusing a local transfer number. [Regression](../../support/statements/reconciliation_test.go) checks distinct debtor BICs and replay. |
| DE-42 | 2026-12-27 | product | Review of `0967aba8` reproduced collisions between local accounts. [Regression](../../support/statements/reconciliation_test.go) checks both directions and reversals. |
| DE-42 | 2026-12-27 | product | Review of `9f61ddd1` found missing ultimate parties. [Regression](../../support/statements/reconciliation_test.go) checks separate credits made through one central payer. |
| DE-42 | 2026-12-27 | product | Review of `3c7daf96` found lost dates in referred documents. [Regression](../../support/statements/reconciliation_test.go) checks the same number in different years. |
| DE-42 | 2026-12-27 | product | Review of `1b9a6318` reproduced collisions between separate charges and the underlying payment. [Regression](../../support/statements/reconciliation_test.go) checks two charges sharing the transfer UETR. |
| DE-42 | 2026-12-27 | product | Review of `84c34f1b` found missing XRTN and RPCR markers. [Regression](../../support/statements/reconciliation_test.go) checks all three [SWIFT §12.1 codes](https://www.swift.com/sites/default/files/files/pmpg-interbank-statement-creation-market-practice-final-version.pdf#page=38). |
| DE-42 | 2026-12-27 | product | Review of `814df4ab` found corrections treated as new bookings with only a servicer transaction identifier. [Regression](../../support/statements/reconciliation_test.go) checks amount changes with and without automatic matching. |
| DE-37 | 2026-12-24 | verified | [2025–26 startup, exact threshold and crossing](countries/de/vat/DE-37-small-business-turnover-thresholds.md) · [Test](../../tests/feature/german_vat_report_test.go) · [UStG § 19](https://www.gesetze-im-internet.de/ustg_1980/__19.html) |
| DE-38 | 2026-12-24 | partial | [Receipt allocation and excluded fixed assets](countries/de/vat/DE-38-qualifying-receipts.md) · [Test](../../tests/feature/german_vat_report_test.go) · [UStG § 19](https://www.gesetze-im-internet.de/ustg_1980/__19.html) |
| DE-39 | 2026-12-24 | partial | [Advance, final balance and signed refund](countries/de/vat/DE-39-vat-recognition-dates.md) · [Test](../../tests/feature/german_vat_report_test.go) · [UStG § 13](https://www.gesetze-im-internet.de/ustg_1980/__13.html) |
| DE-33 | 2026-12-24 | partial | [2026 UStVA boxes and period limits](countries/de/vat/DE-33-advance-vat-return.md) · [Test](../../tests/feature/german_vat_report_test.go) · [BMF 2026 USt 1 A and instructions](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Umsatzsteuer/2025-12-29-vordruckmuster-USt-voranmeldung-2026.pdf?__blob=publicationFile&v=2) |
| DE-34 | 2026-12-24 | partial | [2026 partial input and self-assessment](countries/de/vat/DE-34-input-vat-and-eu-purchases.md) · [Test](../../tests/feature/german_vat_report_test.go) · [UStG § 15](https://www.gesetze-im-internet.de/ustg_1980/__15.html) |
| DE-35 | 2026-12-24 | partial | [2026 ZM grouping and split destinations](countries/de/vat/DE-35-recapitulative-statement.md) · [Test](../../tests/feature/german_vat_report_test.go) · [UStG § 18a](https://www.gesetze-im-internet.de/ustg_1980/__18a.html) |
| DE-44 | 2026-12-24 | product | [ECB payment reference rate](countries/de/banking/DE-44-ecb-payment-rate.md) · [Test](../../tests/feature/german_payment_rates_test.go) |
| DE-50 | 2026-12-24 | partial | [DATEV monthly postings](countries/de/accounting/DE-50-datev-postings.md) · [Test](../../tests/feature/german_accounting_test.go) |
| DE-51 | 2026-12-24 | partial | [EÜR cash timing](countries/de/accounting/DE-51-eur-cash-timing.md) · [Test](../../tests/feature/german_accounting_test.go) |
| DE-52 | 2026-12-24 | partial | [EÜR field assignment](countries/de/accounting/DE-52-eur-fields.md) · [Test](../../tests/feature/german_accounting_test.go) |
| DE-39 | 2026-12-24 | partial | [Receipt-month conversion and signed refunds](countries/de/vat/DE-39-vat-recognition-dates.md) · [Evidence](../../tests/feature/german_vat_report_test.go) |
| DE-33 | 2026-12-24 | partial | [Period changes, worksheet scope and mobile source lines](countries/de/vat/DE-33-advance-vat-return.md) · [Evidence](../../tests/e2e/tests/accounting.spec.ts) |
| DE-34 | 2026-12-24 | partial | [Service advances and small business liability with no input deduction](countries/de/vat/DE-34-input-vat-and-eu-purchases.md) · [Evidence](../../tests/feature/accounting_reports_test.go) |
| DE-50 | 2026-12-24 | partial | [Keep original receipt metadata during PDF generation](countries/de/accounting/DE-50-datev-postings.md) · [Evidence](../../tests/feature/german_accounting_test.go) |
| DE-52 | 2026-12-24 | partial | [Select categories with the payment ledger in one database statement](countries/de/accounting/DE-52-eur-fields.md) · [Evidence](../../tests/feature/german_accounting_test.go) |
| DE-39 | 2026-12-24 | partial | [Linked foreign advance and remaining supply](../../tests/feature/german_vat_report_test.go) · [UStG § 16(6)](https://www.gesetze-im-internet.de/ustg_1980/__16.html) |
| DE-33 | 2026-12-24 | partial | [Prepaid service in box 21](../../tests/feature/german_vat_report_test.go) · [UStG § 18b](https://www.gesetze-im-internet.de/ustg_1980/__18b.html) |
| DE-34 | 2026-12-24 | partial | [Cumulative deduction and source dates](../../support/tax/countries/de/vatreport/report_test.go) · [UStG § 13b(4)](https://www.gesetze-im-internet.de/ustg_1980/__13b.html) and [§ 15](https://www.gesetze-im-internet.de/ustg_1980/__15.html). Carrying the rounding residual is a product decision. |
| DE-35 | 2026-12-24 | partial | [Full prepaid supply in ZM](../../tests/feature/german_vat_report_test.go) · [UStG § 18a](https://www.gesetze-im-internet.de/ustg_1980/__18a.html) |
| DE-50 | 2026-12-24 | partial | [Reconciled bands and atomic posting rejection](../../support/tax/countries/de/accounting/exports_test.go). External DATEV import remains unconfirmed. |
| DE-51 | 2026-12-24 | unchanged | [Review window and shared ledger allocation](../../support/tax/countries/de/accounting/exports_test.go) preserve the cash date and rounding. |
| DE-52 | 2026-12-24 | partial | [Field 185 and uncertain supplier tax](../../tests/feature/german_input_vat_test.go) · [UStG § 15](https://www.gesetze-im-internet.de/ustg_1980/__15.html) |
| DE-53 | 2026-12-24 | product | [Domestic input review](countries/de/accounting/DE-53-domestic-input-review.md) · [Paired EÜR and DATEV downloads](../../tests/feature/german_input_vat_test.go) |
| DE-37 | 2026-12-25 | unchanged | [The gauge follows the current total](../../tests/e2e/tests/accounting.spec.ts). [First crossing and prior-year eligibility](../../support/tax/countries/de/vatreport/report_test.go) retain the same thresholds. |
| DE-38 | 2026-12-25 | unchanged | [An edited invoice keeps its original exclusion after VAT registration](../../tests/feature/german_vat_report_test.go). The receipt calculation is unchanged. |
| DE-34 | 2026-12-25 | unchanged | [An edited purchase keeps its deduction after a VAT status change](../../tests/feature/german_vat_report_test.go). The allocation still uses the stored percentage. |
| DE-50 | 2026-12-25 | unchanged | [Snapshot for EXTF and correction PDF](../../tests/feature/datev_snapshot_test.go) · [Unsupported rates and sub-cent amounts are checked with reconciled totals](../../support/tax/countries/de/accounting/exports_test.go). The posting rules are unchanged. |
| DE-51 | 2026-12-25 | product | [Overpayments stop both cash files, including payments across years](../../tests/feature/german_accounting_test.go). [Signed corrections and invalid carry-in](../../support/tax/countries/de/accounting/exports_test.go) use the same bounds. |
| DE-50 | 2026-12-27 | partial | [Domestic § 19 sales](countries/de/accounting/DE-50-datev-postings.md) · [EXTF test](../../support/tax/countries/de/accounting/exports_test.go). Check both charts for 2025 and 2026 with a blank BU key. Import into DATEV remains unverified. |
| BANK-08 | 2026-12-27 | product | [Ambiguous CAMT message](../../tests/feature/bank_international_test.go) stays unpaired on import and replay. |
| DE-40 | 2026-12-27 | product | [Issuer reference matching](../../actions/bank_pairing.go) validates the full numeric reference before dropping leading zeros. The CAMT example matches 001234 and leaves “Invoices 12 and 34” for review. |
| DE-39 | 2026-12-27 | partial | [Zero-gross correction](countries/de/vat/DE-39-vat-recognition-dates.md) · [Test](../../support/tax/countries/de/vatreport/report_test.go). For 2026 Ist worksheets, retain both bands for review. A set-off date requires evidence under [UStAE 13.6](https://usth.bundesfinanzministerium.de/usth/2022/A-Umsatzsteuergesetz/IV-Steuer-und-Vorsteuer/Paragraf-13/ae-13-6.html). |
| DE-39 | 2026-12-27 | partial | [Foreign advance and supply balance](countries/de/vat/DE-39-vat-recognition-dates.md) · [Test](../../support/tax/countries/de/vatreport/report_test.go). Apply the supply rate to the remaining foreign amounts under [UStG § 16(6)](https://www.gesetze-im-internet.de/ustg_1980/__16.html). |
| DE-39 | 2026-12-27 | partial | [Monthly conversion](countries/de/vat/DE-39-vat-recognition-dates.md) · [Test](../../support/tax/countries/de/vatreport/report_test.go). Compare one January payment and two permutations of three receipts using the same monthly quote under [UStG § 16(6)](https://www.gesetze-im-internet.de/ustg_1980/__16.html). |
| DE-34 | 2026-12-27 | partial | [Foreign EU service advance](countries/de/vat/DE-34-input-vat-and-eu-purchases.md) · [PostgreSQL test](../../tests/feature/german_vat_report_test.go). January and February 2026 tax of EUR 6.70 and EUR 6.65 follows [UStG § 13b(1), (4)](https://www.gesetze-im-internet.de/ustg_1980/__13b.html) and [§ 16(6)](https://www.gesetze-im-internet.de/ustg_1980/__16.html) when payment and receipt fall in the same month. |

## Germany on 27 December 2026

| ID | Date | Result | Evidence |
| --- | --- | --- | --- |
| DE-37 | 2026-12-27 | verified | [2025–26 thresholds](countries/de/vat/DE-37-small-business-turnover-thresholds.md) · [UStG § 19(1)–(2)](https://www.gesetze-im-internet.de/ustg_1980/__19.html) · [BMF 19.1(2)–(3)](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Umsatzsteuer/Umsatzsteuer-Anwendungserlass/2025-03-18-sonderregelung-kleinunternehmer.pdf?__blob=publicationFile&v=3) · [Two same-day EUR 15,000 receipts exceed the start-year limit. The app withholds an ambiguous invoice link.](../../tests/feature/german_vat_report_test.go) |
| DE-37 | 2026-12-27 | product | [Same-day refunds in 2025 and 2026](countries/de/vat/DE-37-small-business-turnover-thresholds.md) · [UStG § 19](https://www.gesetze-im-internet.de/ustg_1980/__19.html) · [Both invoice orders require review at EUR 24,000 and suppress the later link at EUR 26,000.](../../tests/feature/german_vat_report_test.go) |

## Germany on 27 December 2026 · VAT bands in 2025 and 2026 exports

| ID | Date | Result | Evidence |
| --- | --- | --- | --- |
| DE-50 | 2026-12-27 | partial | [DATEV tax keys 8 and 9](https://www.datev.de/dnlexom/v2/content/files/st11592191627_de.pdf#page=47) · [The domestic batch posts EUR 2,033 and reverses EUR 833. The Austrian batch stops for review.](../../tests/feature/german_input_vat_test.go) External import remains open. |
| DE-52 | 2026-12-27 | partial | [BMF 2025](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Einkommensteuer/2025-08-29-anlage-EUER-2025.pdf?__blob=publicationFile&v=3#page=3) · [BMF 2026](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Einkommensteuer/2026-09-01-anlage-EUER-2026.pdf?__blob=publicationFile&v=3#page=3) · [EUR 1,200 and EUR 0.02 with zero net VAT still belong in field 112. Mixed rates including zero require review.](../../tests/feature/german_accounting_test.go) |
| DE-53 | 2026-12-27 | product | [UStG § 15(1) no. 1](https://www.gesetze-im-internet.de/ustg_1980/__15.html) · [DATEV and EÜR check the supplier for each input band even when VAT cancels or rounds to zero.](../../tests/feature/german_input_vat_test.go) The country check is a product safeguard. |
| DE-50 | 2026-12-27 | partial | [DATEV 2025](https://apps.datev.de/myupdates/delivery/products/del.delivery.765/product/del.delivery.765_product.27206) · [2026 charts](countries/de/accounting/DE-50-datev-postings.md) · [The EUR 100 exclusion prompts account review in both years.](../../tests/feature/german_accounting_test.go) Import remains unverified. |
| DE-52 | 2026-12-27 | partial | [BMF 2025](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Einkommensteuer/2025-08-29-anlage-EUER-2025.pdf?__blob=publicationFile#page=3) · [BMF 2026](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Einkommensteuer/2026-09-01-anlage-EUER-2026.pdf?__blob=publicationFile&v=3#page=3) · [Lines 12 and 13. The EUR 100 receipt counts once in 111 and retains both timing and field 119 warnings.](../../tests/feature/german_accounting_test.go) |

## Document rates on 27 December 2026

| ID | Date | Result | Evidence |
| --- | --- | --- | --- |
| DOC-09 | 2026-12-27 | product | [Proforma payment](../../tests/feature/invoice_advances_test.go) retains the manual rate for a US issuer without a quote. [German advances](../../tests/feature/company_currency_test.go) use the applicable fixed or monthly rate. |

## Laravel authentication on 27 December 2026

| ID | Date | Result | Evidence |
| --- | --- | --- | --- |
| OPS-05 | 2026-12-27 | product | [Password](../../tests/feature/login_test.go) and [challenge](../../tests/feature/two_factor_challenge_test.go) checks have separate five-attempt buckets. One attempt returns every 12 seconds. |
| OPS-09 | 2026-12-27 | product | The [confirmation](../../tests/feature/password_confirmation_test.go) expires at three hours and the [challenge](../../tests/feature/two_factor_challenge_test.go) at ten minutes. |
| OPS-25 | 2026-12-27 | product | [RFC 6238 §§4–6](https://www.rfc-editor.org/rfc/rfc6238.html#section-4.2) and [replay check](../../tests/feature/two_factor_challenge_test.go). After step 3 succeeds, steps 2 and 3 cannot be used. |
| OPS-26 | 2026-12-27 | product | [Confirmation and regeneration](../../tests/feature/two_factor_test.go) issue eight codes. [Concurrent redemption](../../tests/feature/concurrent_writes_test.go) consumes one. |
| ACT-60 | 2026-12-27 | unchanged | [Laravel tokens](../../actions/api.go) retain the two-hour lifetime. The [API test](../../tests/feature/api_test.go) checks access one minute before and after expiry. |

## Laravel query builder on 27 December 2026

| ID | Date | Result | Evidence |
| --- | --- | --- | --- |
| DOC-32 | 2026-12-27 | unchanged | [Payment total update](../../actions/payments.go#L162) retains the PostgreSQL sum and zero at the document scale. [Currency scale](../../tests/feature/payment_currency_test.go#L8) and [payment removal](../../tests/feature/invoice_payments_test.go#L96) scenarios passed before and after the change. |

## EET renewal workflow on 27 December 2026

| ID | Date | Result | Evidence |
| --- | --- | --- | --- |
| TAX-53 | 2026-12-27 | verified | [CA EET v2, pp. 5–7](https://eet.gov.cz/assets/cs/cmsmedia/pro-vyvojare/CAEET_postupy_zadost_certifikat_v2.pdf#page=5). [EET tests](../../tests/feature/eet_test.go) verify the 30-day gate, the deadline from a 120-second poll interval, and the 24-hour refusal retry. |
| TAX-54 | 2026-12-27 | unchanged | The [owner warning tests](../../tests/feature/eet_test.go) verify the 20-day threshold and a single warning after rejection. |

## Repeated goal months and workflow pruning on 27 December 2026

| ID | Date | Result | Evidence |
| --- | --- | --- | --- |
| REP-62 | 2026-12-27 | product | [distinctMonths](../../actions/reports.go) rejects a plan with the same month twice. The [goals scenario](../../tests/feature/reports_test.go) sends January twice and verifies that the saved profit plan stays 700.00. |
| OPS-11 | 2026-12-27 | product | [Schedule](../../commands/schedule.go) deletes workflow runs once a day, 24 hours after they finish. |

## Deal model relations on 27 December 2026

| ID | Date | Result | Evidence |
| --- | --- | --- | --- |
| REP-41 | 2026-12-27 | unchanged | [DealBoardOf](../../actions/deals.go#L268) adds the same open amounts as the former SQL sum, as exact decimals of the loaded deals. [Stage totals](../../tests/feature/deals_test.go#L475): 1,000 and 600 yen beside a closed 900 give 1,600; 0.1 and 0.2 give 0.30. |
| ACT-11 | 2026-12-27 | unchanged | [Deal counts](../../actions/deal_flows.go#L56) come from a model relation and still include every status. [Counts](../../tests/feature/deals_test.go#L159) cover used, unused and stageless pipelines. |

## Multipart inbox uploads on 27 December 2026

| ID | Date | Result | Evidence |
| --- | --- | --- | --- |
| OPS-04 | 2026-12-27 | product | The API takes the same multipart form as the web page. [API tests](../../tests/feature/api_expenses_test.go) accept 4,194,304 bytes and a 255-character name, and refuse one byte or one character more. |

## Stock movements through Laravel builders on 27 December 2026

| ID | Date | Result | Evidence |
| --- | --- | --- | --- |
| REP-43 | 2026-12-27 | unchanged | The guard compares the same sums. [Negative stock](../../tests/feature/inventory_test.go#L211) passed before and after the change. |
| REP-53 | 2026-12-27 | unchanged | The guard compares the same sums. [Document edits](../../tests/feature/inventory_test.go#L369) passed before and after the change. |
| REP-45 | 2026-12-27 | unchanged | [setMove](../../actions/inventory_moves.go#L210) stores the same signed quantity and local price. [Foreign movements](../../tests/feature/inventory_test.go#L230) passed before and after the change. |

## German reports for 2027 on 28 December 2026

Supported years became typed tables. Rules entered 2027 only where a primary source for 2027 was opened. The [Jahressteuergesetz 2026](https://www.recht.bund.de/eli/bund/bgbl-1/2026/408) is the only act listed as changing the UStG from 1 January 2027 on [gesetze-im-internet.de](https://www.gesetze-im-internet.de/ustg_1980/BJNR119530979.html). It changes neither rates nor §§ 18a, 18b, 19 and 20 for 2027. Its changes to §§ 16 and 18 for 2027 are editorial.

| ID | Date | Result | Evidence |
| --- | --- | --- | --- |
| DE-33 | 2026-12-28 | verified | [ELSTER UStVA 2027](https://www.elster.de/eportal/helpGlobal?themaGlobal=help_ustva_2027) keeps boxes 81, 86, 41, 43, 21, 45, 60, 89, 93, 46/47, 66, 61 and 67 and full-euro bases. [UStG § 12](https://www.gesetze-im-internet.de/ustg_1980/__12.html) keeps 19% and 7%. The [BMF letter](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Umsatzsteuer/2026-12-22-vordruckmuster-USt-voranmeldung-2027.html) refused automated requests. [January 2027 gives boxes 81 EUR 250/47.50, 86 EUR 40/2.80 and 66 EUR 19.00, balance EUR 31.30. December 2026 stays at EUR 19.00. 2028 is refused.](../../tests/feature/german_year_change_test.go) |
| DE-35 | 2026-12-28 | verified | [UStG § 18a](https://www.gesetze-im-internet.de/ustg_1980/__18a.html) and [§ 18b](https://www.gesetze-im-internet.de/ustg_1980/__18b.html) are unchanged for 2027. The act changes § 18a from 1 July 2029 only. [The BZSt](https://www.bzst.de/DE/Unternehmen/Umsatzsteuer/ZusammenfassendeMeldung/zusammenfassendemeldung_node.html) keeps the 25-day deadline. |
| DE-37 | 2026-12-28 | verified | [UStG § 19](https://www.gesetze-im-internet.de/ustg_1980/__19.html) is unchanged and [ELSTER UStVA 2027](https://www.elster.de/eportal/helpGlobal?themaGlobal=help_ustva_2027) repeats EUR 25,000 and EUR 100,000. [EUR 25,000.00 received by 30 December leaves 2027 normal. Another cent on 31 December makes it ineligible.](../../tests/feature/german_year_change_test.go) |
| DE-50 | 2026-12-28 | verified | The [2027 SKR03 and SKR04 charts](https://wissensplattform.apps.datev.de/help/document/0907818) keep 8192/4184, 8400/4400, 8300/4300 and 4900/6300. The [2027 tax keys](https://wissensplattform.apps.datev.de/help/document/0907055) keep 8 and 9. [None is retired in 2027.](https://wissensplattform.apps.datev.de/help/document/1029365) [A January 2027 SKR04 batch posts EUR 120 to 4184.](../../tests/feature/german_year_change_test.go) |
| DE-51 | 2026-12-28 | unchanged | [BGBl. 2026 I Nr. 408](https://www.recht.bund.de/eli/bund/bgbl-1/2026/408) and [Nr. 412](https://www.recht.bund.de/eli/bund/bgbl-1/2026/412) leave [EStG § 11](https://www.gesetze-im-internet.de/estg/__11.html) and § 4(3) unchanged in 2027. The cash split code did not change. |
| DE-52 | 2026-12-28 | partial | No Anlage EÜR 2027 was found on the BMF site. [The 2027 worksheet leaves the lines open and names the 2026 form for the field numbers. 2026 keeps line 12 for field 111.](../../tests/feature/german_year_change_test.go) |

## German monthly rates from the Bundesbank on 28 December 2026

The bundled BMF table was replaced by a lookup. [UStG § 16(6)](https://www.gesetze-im-internet.de/ustg_1980/__16.html) still refers to the averages the BMF publishes.

| ID | Date | Result | Evidence |
| --- | --- | --- | --- |
| DE-36 | 2026-12-28 | product | All 319 bundled quotes for January to November 2026 were compared with the [Bundesbank statistics API](https://api.statistiken.bundesbank.de/rest/data/BBEX3/M.USD.EUR.BB.AC.A02?startPeriod=2026-01&endPeriod=2026-01&detail=dataonly&format=sdmx_csv). 318 are equal. NOK in March 2026 is 11.1658 instead of 11.1657. The BMF site refused automated requests, so that value was not rechecked. December was not listed yet. [Tests](../../support/tax/countries/de/monthly_rates_test.go) cover month end, one request per month, outages and unexpected answers. |
| DE-25 | 2026-12-28 | unchanged | Conversion and rounding did not change. [USD 117,380 in January still gives EUR 100,000.00 and CZK 15.13 in June gives EUR 0.63.](../../tests/feature/german_rates_test.go) |
| DE-39 | 2026-12-28 | unchanged | The worksheet receives its quotes as input. [January and February receipts give the same tax.](../../support/tax/countries/de/vatreport/report_test.go) [An outage excludes the receipt with a review note, and the next request restores EUR 190.00.](../../tests/feature/german_rates_test.go) |
| DOC-08 | 2026-12-28 | product | The German lookup now requests a closed month. [An outage refuses a new document without a rate, accepts an entered one and lets existing documents keep theirs.](../../tests/feature/german_rates_test.go) |
| DE-44 | 2026-12-28 | product | The rate now comes from the [Bundesbank statistics API](https://api.statistiken.bundesbank.de/rest/data/BBEX3/D.USD.EUR.BB.AC.000?startPeriod=2026-12-24&endPeriod=2026-12-24&detail=dataonly&format=sdmx_csv) instead of the ECB files. All 6,397 days from 2 January 2002 to 24 December 2026 were compared with the [ECB history](https://www.ecb.europa.eu/stats/eurofxref/eurofxref-hist.xml) for USD, JPY, GBP and CZK. Every rate is equal, and the days without a rate match the closing days in the code. [Tests](../../support/tax/countries/de/payment_rates_test.go) cover closing days, one request per day and a day that is not published yet. |

## Czech VAT for 2027 on 28 December 2026

[Act 180/2026 Sb.](https://www.zakonyprolidi.cz/cs/2026-180) and [Act 215/2026 Sb.](https://www.zakonyprolidi.cz/cs/2026-215) are the only acts listed as [changing the VAT Act from 1 January 2027](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20270101/historie). A comparison of the [2026](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101) and [2027](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20270101) wording shows changes to §§ 19c, 46, 55a, 62, 72, 74b, 77a and 82, annexes 2 and 3 and the transitional provisions only.

| ID | Date | Result | Evidence |
| --- | --- | --- | --- |
| TAX-34 | 2026-12-28 | verified | Supplements now accept 2027 and still refuse other years. No 2027 change touches lines 7–9, 42–45, 60 or 61–66. The [DPHDP3 XSD](https://adisspr.mfcr.cz/adis/jepo/schema/dphdp3_epo2.xsd) is byte-identical to the [local copy](../../tests/feature/testdata/epo/dphdp3.xsd), and the [2027 instructions](https://financnisprava.gov.cz/assets/tiskopisy/5412_23.pdf#page=3) only date the car cap and § 77a. [A January 2027 supplement gives 710 output, 754 deduction and 44 refundable, and 2028 is refused.](../../tests/feature/vat_supplement_test.go#L49) |
| DOC-26 | 2026-12-28 | verified | [Act 180/2026 Sb., § 32 point 13](https://www.zakonyprolidi.cz/cs/2026-180) moves non-alcoholic drinks served in catering from 21% to 12%, and its § 33(1) keeps 2026 law for liabilities that arose before 2027. Under unchanged [§ 37a](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20270101#p37a) a 2026 advance at 21% keeps its rate. [1,000 net at 12% after 500 + 105 at 21% now gives 165 VAT and 560 due instead of 120 and 515.](../../support/documents/czech_vat_regression_test.go#L48) [The January 2027 return now shows 50,000 and 6,000 on line 2 instead of −50,000 and −10,500 on line 1 with 100,000 and 12,000 on line 2.](../../tests/feature/vat_statements_test.go#L100) Advances the split cannot place are [refused](../../tests/feature/document_amounts_regression_test.go#L169). [A 21% service beside a 12% line still settles per rate.](../../tests/feature/document_amounts_regression_test.go#L192) |
| DOC-56 | 2026-12-28 | product | The split now also places a 21% advance received before 2027 against a 12% line supplied from 2027. The quantity and fallback rules did not change. [The 2024 internal split tests](../../support/documents/rate_change_test.go) pass unchanged. |
