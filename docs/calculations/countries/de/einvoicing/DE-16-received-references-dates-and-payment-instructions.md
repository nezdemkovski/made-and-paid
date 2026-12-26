# DE-16 · Received references dates and payment instructions

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Choose a single set of payment details for an expense.

## Legal basis

Product mapping of fields associated with [UStG § 14](https://www.gesetze-im-internet.de/ustg_1980/__14.html). The first instalment need not be the final due date.

## Current implementation

[read.go](../../../../../support/tax/countries/de/xinvoice/read.go) · [expense_prefills.go](../../../../../actions/expense_prefills.go)

## Formula and rounding

Join the invoice series and code with a hyphen, trim outer hyphens and discard blank text. Prefill the issue date and use it as the initial tax point. Prefer an explicit operation date, then the actual delivery date, then a single-day invoicing period with identical start and end dates. A multi-day period alone cannot identify the supply day. Use the first due date and the first credit transfer entry for IBAN, BIC and account number. Copy the payment reference separately.

## Expected calculation and worked example

Series 2026 and code 0001 give 2026-0001. An issue date of 1 December and first due date of 15 December 2026 remain separate. A 30 November delivery or one-day export period prefills 30 November instead of 1 December.

## Edge cases

Missing fields leave the corresponding form defaults. The reader does not sort instalments or aggregate transfers. No payment is executed.

## Tests

[German completeness scenarios](../../../../../support/documents/german_completeness_test.go) · [Export periods and delivery events](../../../../../support/documents/german_export_test.go) · [xinvoice_test.go](../../../../../support/tax/countries/de/xinvoice/xinvoice_test.go) · [einvoices_test.go](../../../../../tests/feature/einvoices_test.go)
