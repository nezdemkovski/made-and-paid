# Browser and template calculations

[Calculation map](README.md) · [Shared display formulas](operations.md) · [Czech checks](cz.md)

Product behavior at `c569ad6`. These rules describe local inputs, selection, counters and rendering. The source of a payable amount, tax result or stock value remains the linked domain register. A control limit describes the browser only. Test links identify related scenarios, without implying execution or complete coverage.

The inventory includes application TypeScript and JavaScript, document and mail templates. It groups calculations that share one result. Static design dimensions, ordinary CSS layout, literal copy, generated assets, routing and isolated component visibility checks are outside the count.

**Review point.** Several components coerce decimal strings with `Number` to decide whether to show a field or accept a value. See the rate editors, payment states, deductions and tag filters. These decisions can differ from exact decimal comparisons. The inventory records them without changing implementation.


## Decimal inputs and rendering

| ID | Calculation | Status |
|---|---|---|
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

## Dates, scheduling and tax forms

| ID | Calculation | Status |
|---|---|---|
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

## Charts and dashboard

| ID | Calculation | Status |
|---|---|---|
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

## Selection, limits and counters

| ID | Calculation | Status |
|---|---|---|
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

## Accessibility and visual output

| ID | Calculation | Status |
|---|---|---|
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

## Additional rules from the coverage review

| ID | Calculation | Status |
|---|---|---|
| [WEB-89](shared/browser/WEB-89-dashboard-editor-slot-numbering-and-limits.md) | Dashboard editor slot numbering and limits | Product |
| [WEB-90](shared/browser/WEB-90-dashboard-layout-equivalence.md) | Dashboard layout equivalence | Product |
| [WEB-91](shared/browser/WEB-91-foreign-price-fallback-in-the-inventory-picker.md) | Foreign price fallback in the inventory picker | Product |

## Printing and editor decisions

| ID | Calculation | Status |
|---|---|---|
| [UI-201](shared/browser/UI-201-printed-vat-currency-columns.md) | Printed VAT currency columns | Product |
| [UI-202](shared/browser/UI-202-printed-settlement-vat-table.md) | Printed settlement VAT table | Product |
| [UI-203](shared/browser/UI-203-goal-editor-month-matching.md) | Goal editor month matching | Product |
| [UI-204](shared/browser/UI-204-keyboard-shortcut-sequence-timeout.md) | Keyboard shortcut sequence timeout | Product |
| [UI-205](shared/browser/UI-205-bank-account-icon-palette.md) | Bank account icon palette | Product |
| [UI-206](shared/browser/UI-206-printed-bank-identifier-selection.md) | Printed bank identifier selection | Product |
| [UI-207](shared/browser/UI-207-printed-document-date-selection.md) | Printed document date selection | Product |
| [UI-208](shared/browser/UI-208-payment-dialog-balance-visibility.md) | Payment dialog balance visibility | Product |
| [UI-209](shared/browser/UI-209-invoice-rate-emptiness.md) | Invoice rate emptiness | Product |

## Expression review, 24 December 2026

| ID | Calculation | Status |
|---|---|---|
| [UI-210](shared/browser/UI-210-contact-payment-delay-label.md) | Contact payment delay label | Product |
| [UI-211](shared/browser/UI-211-invoice-due-countdown.md) | Invoice due countdown | Product |
| [UI-212](shared/browser/UI-212-dashboard-bucket-navigation.md) | Dashboard bucket navigation | Product |
