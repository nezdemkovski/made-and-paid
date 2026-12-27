# Banking, schedules and display

[Register](README.md) · [Czechia](cz.md)

These rules describe product behavior and file formats. Test links identify examples. See the register for the scope of the test run.

## Bank and cash balances

| ID | Calculation | Status |
|---|---|---|
| [BANK-01](shared/banking/BANK-01-opening-balance-precision.md) | Opening balance precision | Product |
| [BANK-02](shared/banking/BANK-02-bank-and-cash-balances.md) | Bank and cash balances | Product |
| [BANK-03](shared/banking/BANK-03-csv-amount-parsing.md) | CSV amount parsing | Product |
| [BANK-04](shared/banking/BANK-04-credit-and-debit-columns.md) | Credit and debit columns | Product |
| [BANK-05](shared/banking/BANK-05-gpc-amounts-and-dates.md) | GPC amounts and dates | Product |
| [BANK-06](shared/banking/BANK-06-statement-import-counts.md) | Statement identifiers, replay checks and import counts | Product |
| [BANK-07](shared/banking/BANK-07-account-matching-tolerance.md) | Account matching tolerance | Product |
| [BANK-08](shared/banking/BANK-08-unique-automatic-payment-pairing.md) | Unique payment references and ambiguous remittance text | Product |

Examples include [CSV](../../support/statements/csv_test.go), [GPC](../../support/statements/boundaries_test.go#L66), [matching](../../tests/feature/bank_pairing_test.go), [movements](../../tests/feature/bank_test.go).

## Document numbers and schedules

| ID | Calculation | Status |
|---|---|---|
| [NUM-01](shared/numbering/NUM-01-number-series-period.md) | Number series period | Product |
| [NUM-02](shared/numbering/NUM-02-next-available-document-number.md) | Next available document number | Product |
| [NUM-03](shared/numbering/NUM-03-automatic-payment-reference.md) | Automatic payment reference | Product |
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

Examples include [series](../../tests/feature/number_series_test.go), [short months](../../support/recurrence/recurrence_test.go#L29), [resuming](../../tests/feature/generator_resume_dates_test.go), [emails](../../tests/feature/email_automation_test.go).

## Counters and display

| ID | Calculation | Status |
|---|---|---|
| [UI-01](shared/display/UI-01-money-precision.md) | Money precision | Product |
| [UI-02](shared/display/UI-02-goal-percentage-input.md) | Goal percentage input | Product |
| [UI-03](shared/display/UI-03-category-sector-angles.md) | Category sector angles | Product |
| [UI-04](shared/display/UI-04-readable-axis-steps.md) | Readable axis steps | Product |
| [UI-05](shared/display/UI-05-monthly-api-usage.md) | Monthly API usage | Product |
| [UI-06](shared/display/UI-06-company-record-counts.md) | Company record counts | Product |
| [UI-07](shared/display/UI-07-background-process-health.md) | Background process health | Product |

## Additional rules from the coverage review

| ID | Calculation | Status |
|---|---|---|
| [BANK-09](shared/banking/BANK-09-account-usage-checks.md) | Account usage checks | Product |
| [BANK-10](shared/banking/BANK-10-bank-account-selection-by-currency.md) | Bank account selection by currency | Product |
| [DATE-13](shared/schedules/DATE-13-reminder-offset-and-clock-limits.md) | Reminder offset and clock limits | Product |
| [DATE-14](shared/schedules/DATE-14-recurrence-interval-and-payment-term-bounds.md) | Recurrence interval and payment term bounds | Product |
| [DATE-15](shared/schedules/DATE-15-recurring-expense-start-and-resume-checks.md) | Recurring expense start and resume checks | Product |
| [DATE-16](shared/schedules/DATE-16-mcp-invoice-resume-date-preview.md) | MCP invoice resume date preview | Product |

## Reminder history

| ID | Calculation | Status |
|---|---|---|
| [SQL-103](shared/schedules/SQL-103-overdue-reminder-history.md) | Overdue reminder history | Product |
