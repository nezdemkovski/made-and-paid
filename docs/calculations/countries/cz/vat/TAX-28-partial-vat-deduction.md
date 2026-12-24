# TAX-28 · Partial VAT deduction

[Register](../../../README.md) · [Czechia / vat](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026 · [Scenario corrections](../../../reviews.md#scenario-corrections)

## Purpose

Scale deductible base and VAT separately within each rate band.

## Legal basis

[VAT Act § 72(3)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p72) and [GFŘ example 2](https://financnisprava.gov.cz/assets/cs/prilohy/d-seznam-dani/2032-24-Informace-GFR-k-uplatnovani-DPH-u-vybraneho-osobniho.pdf#page=5) limit input VAT before applying [§ 75](https://www.zakonyprolidi.cz/cs/2004-235#p75). [GFŘ on 2027](https://financnisprava.gov.cz/assets/cs/prilohy/d-seznam-dani/Informace_zmeny_oblast_DPH_01012027.pdf#page=4) removes the cap for cars first ready for use in 2027 or later.

[Financial Administration line 47 instructions, page 3](https://financnisprava.gov.cz/assets/tiskopisy/5412_22.pdf#page=3) require the asset once when put into use. The cap applies to input VAT only. A partial-use claim reduces the base and tax proportionally. Line 46 sums lines 40–45, so line 47 cannot give rise to another deduction. This verification covers one qualifying 21% car purchased and put into use in 2024–26 by an existing payer.

## Current implementation

[Eligible dates](../../../../../support/tax/countries/cz/vat/car_period.go) · [Expense defaults](../../../../../actions/document_forms.go) · [Validation](../../../../../actions/expenses.go) · [Purchase date control](../../../../../resources/js/features/expenses/components/expense-form.tsx) · [First use and share controls](../../../../../resources/js/features/vat-reporting/components/expense-vat-fields.tsx) · [Form contract](../../../../../resources/js/types/documents.ts)

[Optional commissioning date](../../../../../database/migrations/2026_12_24_000020_record_car_commissioning.go) · [Commissioned assets and original tax point](../../../../../actions/vat_statements.go) · [Period selection](../../../../../actions/vat_settlement.go) · [Workbook](../../../../../support/tax/countries/cz/overview.go) · [Filing inputs](../../../../../support/tax/country/country.go) · [Return XML](../../../../../support/tax/countries/cz/vat/epo.go)

[deductibleBands](../../../../../support/tax/countries/cz/vat/bands.go#L85), [ComputeReturn](../../../../../support/tax/countries/cz/vat/return.go#L39) · [expenses.go](../../../../../actions/expenses.go) · [expense_changes.go](../../../../../actions/expense_changes.go) · [expense_prefills.go](../../../../../actions/expense_prefills.go) · [expense.go](../../../../../models/expense.go) · [2026_12_24_000001_correct_vat_reporting.go](../../../../../database/migrations/2026_12_24_000001_correct_vat_reporting.go) · [expense-vat-fields.tsx](../../../../../resources/js/features/vat-reporting/components/expense-vat-fields.tsx) · [expense-form.tsx](../../../../../resources/js/features/expenses/components/expense-form.tsx) · [documents.go](../../../../../support/tax/countries/cz/vat/documents.go) · [bands.go](../../../../../support/tax/countries/cz/vat/bands.go) · [amounts.go](../../../../../support/reportquery/amounts.go)

For a Czech issuer the expense form gets the same inclusive 2024–2026 date range as purchase and first-use validation. Use the taxable supply date or, if absent, the issue date to show the car option. Keep a previously selected option visible for correction. The server also checks that first use is on or after the purchase tax point.

## Formula and rounding

Scale each filing band’s base and eligible VAT separately. Keep the full output liability on an EU acquisition. Include the qualifying asset on line 47. For marked acquisitions apply the entered whole percentage to the lesser of the input VAT and CZK 420,000. Round to two places. For mixed activity, keep the separate [§ 76 coefficient](https://www.zakonyprolidi.cz/cs/2004-235#p76) distinct from business use. The cost estimate applies it per expense. The return applies it to the reduced column on line 46 for the whole period.

An explicit first-use date routes only line 47 to that month or its quarter, even across a calendar year boundary. The original acquisition keeps its tax point, control statement, liability and deduction period. The company-scoped asset query selects live marked purchases by first-use date. It reuses their original rate bands, cap and business share. Mixed activity puts the pre-coefficient tax in the reduced column without adding it to line 52 again. A blank date confirms the same period as the deduction.

## Expected calculation and worked example

Base 3,000,000 and VAT 630,000 at 40% use give deductible VAT 168,000, deductible base 1,200,000 and gross less deductible VAT 3,462,000. A December 2025 purchase first used on 3 January 2026 reports the 168,000 deduction and B.2 in December. January and the alternative Q1 return each show 1,200,000 and 168,000 on line 47 with no second claim.

## Edge cases

Dates before the purchase tax point, outside 2024–26 or attached to an unmarked expense are rejected. Duplicating the expense clears the car selection and first-use date. Existing unmarked rows remain unchanged. The filer must establish eligibility. First registration, multi-stage acquisitions, later changes of use and exceptions to the cap require separate evidence. See [annual settlement](TAX-32-input-vat-return-lines.md) for mixed activity.

## Tests

[Date range](../../../../../support/tax/countries/cz/vat/car_period_test.go) checks the first and last eligible dates and the days immediately outside them. [Expense creation](../../../../../tests/feature/expenses_test.go) verifies both dates in the form defaults.

[car_deduction_test.go](../../../../../tests/feature/car_deduction_test.go) · [proportional_test.go](../../../../../support/tax/countries/cz/vat/proportional_test.go) · [report_amounts_test.go](../../../../../tests/feature/report_amounts_test.go) · [Browser edit](../../../../../tests/e2e/tests/vat.spec.ts)
