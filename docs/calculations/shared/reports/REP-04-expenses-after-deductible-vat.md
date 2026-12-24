# REP-04 · Expenses after deductible VAT

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Keep the unrecoverable part of input VAT in business costs.

## Legal basis

[VAT Act § 72(3)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p72) and [GFŘ example 2](https://financnisprava.gov.cz/assets/cs/prilohy/d-seznam-dani/2032-24-Informace-GFR-k-uplatnovani-DPH-u-vybraneho-osobniho.pdf#page=5) limit input VAT before applying [§ 75](https://www.zakonyprolidi.cz/cs/2004-235#p75). [GFŘ on 2027](https://financnisprava.gov.cz/assets/cs/prilohy/d-seznam-dani/Informace_zmeny_oblast_DPH_01012027.pdf#page=4) removes the cap for cars first ready for use in 2027 or later.

## Current implementation

[expenseAmounts](../../../../support/reportquery/amounts.go#L19), [deduction SQL](../../../../support/reportquery/amounts.go#L29), [income estimate](../../../../actions/taxes.go#L370) · [expenses.go](../../../../actions/expenses.go) · [expense_changes.go](../../../../actions/expense_changes.go) · [expense_prefills.go](../../../../actions/expense_prefills.go) · [expense.go](../../../../models/expense.go) · [2026_12_24_000001_correct_vat_reporting.go](../../../../database/migrations/2026_12_24_000001_correct_vat_reporting.go) · [expense-vat-fields.tsx](../../../../resources/js/features/vat-reporting/components/expense-vat-fields.tsx) · [expense-form.tsx](../../../../resources/js/features/expenses/components/expense-form.tsx) · [documents.go](../../../../support/tax/countries/cz/vat/documents.go) · [bands.go](../../../../support/tax/countries/cz/vat/bands.go) · [amounts.go](../../../../support/reportquery/amounts.go)

## Formula and rounding

Calculate the deductible VAT for each document in SQL. Add self-assessed VAT to the invoice amount for reverse charge, then subtract the deduction. For marked acquisitions apply the entered whole percentage to the lesser of the input VAT and CZK 420,000. Round to two places. For mixed activity, keep the separate [§ 76 coefficient](https://www.zakonyprolidi.cz/cs/2004-235#p76) distinct from business use. The cost estimate applies it per expense. The return applies it to the reduced column on line 46 for the whole period.

## Expected calculation and worked example

Base 3,000,000 and VAT 630,000 at 40% use give deductible VAT 168,000, deductible base 1,200,000 and gross less deductible VAT 3,462,000. This is an asset acquisition.

## Edge cases

The filer confirms eligibility and commissioning in the same period for a single 21% car in 2024–26. Existing expenses default to unmarked. For a 1,000 purchase with VAT of 210, a 40% business share and a 60% coefficient recover 50.40. The resulting cost before any further income-tax restrictions is 1,159.60 for either an ordinary invoice or reverse charge. An explicit [business cost](REP-03-reportable-expenses.md) can reduce the amount. The income estimate excludes flagged cars from immediate expenses.

Verification covers initial expense valuation from the supplied classification. Different commissioning periods, subsequent adjustments and final annual coefficient settlement belong to separate events. The SQL amount cannot establish entitlement to the deduction.

## Tests

[Ordinary and reverse-charge costs in both ledgers](../../../../tests/feature/income_expense_test.go#L53)

[car_deduction_test.go](../../../../tests/feature/car_deduction_test.go) · [proportional_test.go](../../../../support/tax/countries/cz/vat/proportional_test.go) · [report_amounts_test.go](../../../../tests/feature/report_amounts_test.go)
