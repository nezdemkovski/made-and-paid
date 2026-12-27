# Model, storage and request boundaries

[Register](README.md) · [Document amounts](documents.md) · [Schedules](operations.md)

These entries describe observed implementation choices. Input ranges are separate from calculations using the accepted values. A storage scale does not establish that the API rejects excess precision. The tests linked below are examples, not evidence of every boundary.

## Financial inputs and stored values

| ID | Calculation | Status |
|---|---|---|
| [MOD-01](shared/models/MOD-01-inventory-price-precision.md) | Inventory price precision | Product |
| [MOD-02](shared/models/MOD-02-inventory-movement-scale-and-direction.md) | Inventory movement scale and direction | Product |
| [MOD-03](shared/models/MOD-03-exchange-rate-storage.md) | Exchange rate storage | Product |
| [MOD-04](shared/models/MOD-04-vat-rate-representation.md) | VAT rate representation | Product |
| [MOD-05](countries/cz/banking/MOD-05-historical-czech-payment-references.md) | Historical Czech payment references | Product |
| [MOD-06](countries/cz/income-tax/MOD-06-tax-form-boundaries.md) | Tax form boundaries | Product |
| [MOD-07](countries/cz/eet/MOD-07-czech-tax-amount-storage.md) | Czech tax amount storage | Product |
| [MOD-08](shared/models/MOD-08-movement-direction-and-pairing.md) | Movement direction and pairing | Product |

DOC-33–35 describe the effective generated columns. Read the [base SQL](../../database/migrations/schema_money.go#L43) together with the [later migration](../../database/migrations/2026_12_20_000003_keep_paid_percent_below_full_while_owed.go#L12). The latter replaces the initial percentage expression. For a debt of 100 and payment of 99.99, current storage reports 99%, not 100%.

## Dates, lists and summaries

| ID | Calculation | Status |
|---|---|---|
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

## Operational limits and timers

These values govern request handling and background work. They do not determine financial totals or guarantee completion times.

| ID | Calculation | Status |
|---|---|---|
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

## Additional rules from the coverage review

| ID | Calculation | Status |
|---|---|---|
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

## Client limits and personal history

| ID | Calculation | Status |
|---|---|---|
| [OPS-27](shared/operations/OPS-27-mcp-client-quota.md) | MCP client quota | Product |
| [OPS-28](shared/operations/OPS-28-mcp-client-metadata-field-limits.md) | MCP client metadata field limits | Product |
| [OPS-29](shared/operations/OPS-29-personal-event-page-size.md) | Personal event page size | Product |

## Expression review, 24 December 2026

| ID | Calculation | Status |
|---|---|---|
| [OPS-30](shared/operations/OPS-30-account-and-profile-name-lengths.md) | Account and profile name lengths | Product |
| [OPS-31](shared/operations/OPS-31-new-password-length.md) | New password length | Product |
| [OPS-32](shared/operations/OPS-32-browser-currency-precision-map.md) | Browser currency precision map | Product |
| [OPS-33](shared/operations/OPS-33-mcp-expense-line-completeness.md) | MCP expense line completeness | Product |
| [OPS-34](shared/operations/OPS-34-contact-picker-result-count.md) | Contact picker result count | Product |
| [OPS-35](shared/operations/OPS-35-inventory-search-term-bounds.md) | Inventory search term bounds | Product |
| [OPS-36](shared/operations/OPS-36-session-list-page-size.md) | Session list page size | Product |
| [OPS-37](shared/operations/OPS-37-mcp-token-and-revocation-body-limits.md) | MCP token and revocation body limits | Product |
| [OPS-38](shared/operations/OPS-38-worksheet-title-length.md) | Worksheet title length | Product |
