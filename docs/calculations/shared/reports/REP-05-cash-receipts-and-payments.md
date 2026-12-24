# REP-05 · Cash receipts and payments

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated inputs

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Assign payments to periods at their local currency value.

## Legal basis

**Review on 24 December 2026** · Czech rules in force in December 2026.

The payment date and recorded bank amount describe cash movement. The [single-entry estimate](../../../../actions/taxes.go#L348) reuses these amounts for tax records. Under [Income Taxes Act § 38(1)(b), (5)–(7)](https://www.zakonyprolidi.cz/cs/1992-586#p38), a non-accounting taxpayer converting foreign income uses the applicable daily rate or the uniform rate consistently for the period. [§ 7b](https://www.zakonyprolidi.cz/cs/1992-586#p7b) also requires asset and debt records. The [Financial Administration guidance for 2025](https://financnisprava.gov.cz/cs/dane/dane/dan-z-prijmu/dotazy-a-odpovedi/dan-z-prijmu-fyzickych-osob/aktualne-k-dani-z-prijmu-fyzickych-osob-2025) identifies daily ČNB rates and the annual rates in GFŘ D-75.

## Current implementation

[Payment entries](../../../../actions/report_payments.go#L36) · [Payment writer](../../../../actions/payment_accounts.go#L86) · [Payment date lookup](../../../../actions/payment_accounts.go#L145) · [Gross amount](../../../../support/reportquery/payments.go#L12) · [Annual tax correction](../../../../support/tax/countries/cz/incometax/earnings.go#L24) · [Annual method validation](../../../../models/tax.go#L191)

## Formula and rounding

Paid and cash flow views include pro formas by payment date. Gross uses the local amount with the original amount as fallback. For cash records, add signed CZK corrections to annual receipts and costs. A nonzero correction requires one declared method for the year, daily or uniform. Both corrections enter the annual projection immediately and the current snapshot from the chosen month. Zero means immediate recognition. Percentage expenses are recomputed from corrected receipts. Double-entry records use separate accrual adjustments.

## Expected calculation and worked example

A receipt of EUR 40 is booked at CZK 980. At an illustrative tax rate of 25, enter +20 as the income correction to report 1,000. Cash remains 980.

## Edge cases

Verified for booked cash and the supplied signed reconciliation. The filer computes and substantiates the correction against all eligible foreign payments. The app does not verify that all foreign payments use one permitted method or derive the uniform annual adjustment. A blank correction preserves the recorded local value.

## Tests

[Foreign receipts](../../../../tests/feature/reports_test.go#L80) · [Local bank amounts](../../../../tests/feature/reports_test.go#L529) · [Correction leaves cash untouched](../../../../tests/feature/income_estimate_test.go#L87) · [Reject mixed or missing methods and defer a future correction](../../../../tests/feature/income_estimate_test.go#L99)
