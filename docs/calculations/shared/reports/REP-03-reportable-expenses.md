# REP-03 · Reportable expenses

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated inputs

**Code reviewed** 24 December 2026 · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Choose the expense amounts included in operating reports.

## Legal basis

**Review on 24 December 2026** · Czech rules in force in December 2026.

[Income Taxes Act § 7b(1)](https://www.zakonyprolidi.cz/cs/1992-586#p7b) requires records broken down sufficiently to determine the tax base. [§ 24(1)](https://www.zakonyprolidi.cz/cs/1992-586#p24) requires substantiation and [§ 25(1)(u)](https://www.zakonyprolidi.cz/cs/1992-586#p25) excludes personal costs. The [Financial Administration example](https://financnisprava.gov.cz/cs/financni-sprava/vysledky-cinnosti/vybrane-nalezy-z-kontrol-fu-rijen-2010) illustrates the exclusion of personal costs. The choice of operating-report filters outside this Czech estimate is a product rule. A wholly personal expense marked non-deductible is correctly absent from the tax-filtered view and remains in cash flow when paid.

## Current implementation

[Expense filter](../../../../actions/report_ledger.go#L88) · [Cost validation](../../../../actions/expenses.go#L193) · [Issued amounts](../../../../support/reportquery/amounts.go#L37) · [Payment history](../../../../support/reportquery/payments.go#L20) · [Cumulative cost](../../../../support/tax/reports/payment_cost.go) · [Estimate](../../../../actions/taxes.go#L371) · [2026_12_24_000002_record_income_tax_cost.go](../../../../database/migrations/2026_12_24_000002_record_income_tax_cost.go)

## Formula and rounding

Issuers with the income-tax capability use the deductible flag for operating reports except cash flow. Issuers without that capability include live expenses regardless of the flag. This filter also applies to the dashboard ledger. The flag defaults to true. Operating reports select gross, net or VAT. Net removes invoice VAT except on reverse charge. The Czech actual-cost estimate removes recoverable VAT, includes unrecovered self-assessed VAT and accepts an explicit business cost in CZK within that ceiling. This amount is independent of the VAT deduction percentage.

For payments in date and ID order, round declared cost × cumulative document-currency paid fraction to two decimals, half away from zero. Clamp the fraction to [0, 1]. Each entry contributes the difference from the preceding rounded amount, including earlier periods. A blank cost preserves the ordinary VAT-based calculation.

## Expected calculation and worked example

A CZK 1,000 bill includes 600.01 of documented business costs. Equal payments in December and January allocate 300.01 and 300.00 respectively. The issued basis takes the full 600.01 in December. Cash flow retains both 500 payments.

## Edge cases

[Paid business cost](SQL-104-paid-business-cost.md) covers the order of multiplication and division at a half-cent boundary.

[Explicit expense cost ceiling](../../countries/cz/income-tax/TAX-71-expense-cost-ceiling.md) covers the input boundaries.

The estimate excludes purchases marked for the passenger-car VAT limit under [§ 25(1)(a)](https://www.zakonyprolidi.cz/cs/1992-586#p25). Enter zero for other capital purchases. Classification, proof, depreciation and any non-proportional attribution of payments require separate review.

## Tests

[An expense marked non-deductible is excluded for CZ and included for DE and US](../../../../tests/feature/reports_test.go#L600).

[Split across years](../../../../tests/feature/income_expense_test.go#L8) · [Capital purchases and business calls](../../../../tests/feature/income_expense_test.go#L25) · [Cost above ceiling rejected](../../../../tests/feature/income_expense_test.go#L43) · [Operating views](../../../../tests/feature/reports_test.go#L161)
