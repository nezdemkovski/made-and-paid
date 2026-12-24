# TAX-32 · Input VAT return lines

[Register](../../../README.md) · [Czechia / vat](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026 · [Scenario corrections](../../../reviews.md#scenario-corrections)

## Purpose

Route deductible amounts separately from tax assessed on purchases.

## Legal basis

[VAT Act §§ 72–73](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p72) govern entitlement. Under [§ 76(2)–(6)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p76) the business share under § 75 applies first. The [filing instructions, line 52](https://financnisprava.gov.cz/assets/tiskopisy/5412_22.pdf#page=3) and [DPHDP3](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3) distinguish full and reduced columns. This check covers the regular 2026 filing.

[Official instructions for lines 53 and 63](https://financnisprava.gov.cz/assets/tiskopisy/5412_22.pdf#page=4) and [VAT Act § 76(7)–(10)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p76) require the current period in the annual total and the signed change on line 53. Line 63 also includes any separate § 78 adjustment on line 60.

## Current implementation

[Settlement controls](../../../../../resources/js/features/vat-filings/components/vat-settlement.tsx) · [Year-end validation and storage](../../../../../actions/vat_settlement.go) · [HTTP form](../../../../../handlers/vatstatements/vatstatements.go) · [Company, year and period key](../../../../../database/migrations/2026_12_24_000011_vat_settlements.go) · [Filing inputs](../../../../../support/tax/country/country.go) · [Czech filing adapter](../../../../../support/tax/countries/cz/cz.go)

[ComputeReturn](../../../../../support/tax/countries/cz/vat/return.go#L101), [deduction fields](../../../../../support/tax/countries/cz/vat/return_lines.go#L83) · [expenses.go](../../../../../actions/expenses.go) · [vat_statements.go](../../../../../actions/vat_statements.go) · [mcp_reports_tax.go](../../../../../actions/mcp_reports_tax.go) · [eligibility.go](../../../../../support/tax/countries/cz/vat/eligibility.go) · [return_totals.go](../../../../../support/tax/countries/cz/vat/return_totals.go) · [epo_forms.go](../../../../../support/tax/countries/cz/vat/epo_forms.go) · [overview.go](../../../../../support/tax/countries/cz/overview.go) · [2026_12_24_000007_record_vat_coefficient.go](../../../../../database/migrations/2026_12_24_000007_record_vat_coefficient.go) · [expense-vat-fields.tsx](../../../../../resources/js/features/vat-reporting/components/expense-vat-fields.tsx)

## Formula and rounding

Enter the applicable annual coefficient as a whole percent for mixed activities. Values of 95 or more become 100. A blank value selects the full column. Apply the business share and any car cap before routing VAT to the full or reduced column on lines 40, 41, 43 and 44. Round the lines to crowns and total each column on line 46. Multiply the reduced column by the coefficient once for line 52. Add that result to the full column for the supported components of line 63. Keep the pre-coefficient amounts in the control statement.

For December or Q4, enter earlier periods’ reduced line 46 totals and allowed line 52 totals as signed whole CZK. Use the actual annual coefficient from the VAT ledger, rounded up to a whole percent with 95–100 treated as 100. Enter the signed § 76(10) difference for assets separately. The app combines the prior and current line 46 amounts, multiplies by the annual percentage, rounds once to whole CZK, subtracts the prior and current line 52 claims, then adds the asset difference. The result changes line 63 once. The provisional coefficient remains in use for the final period on line 52. December and Q4 are independent filing alternatives. Clearing one removes only that entry.

## Expected calculation and worked example

VAT of 210 on a domestic purchase with 100% business use and a 60% coefficient gives 210 in the reduced column of lines 40 and 46, then 126 on line 52. With 50% business use the respective amounts are 105 and 63.

With 210 on each of the earlier and final reduced bases and a provisional 60%, both claims are 126. Annual entitlement at 70% is 294. A −3 asset adjustment gives 294 − 126 − 126 − 3 = 39 on line 53 and 126 + 39 = 165 on line 63 without other deductions. Without a saved settlement the app does not infer a coefficient from sales or previous filings.

## Edge cases

Zero is an explicit coefficient. Conflicting coefficients in a period block the return, spreadsheet and MCP summary. The filer must establish a consistent annual coefficient. This verifies the computation from supplied values for ordinary domestic and self-assessed purchases. Customs imports, early deregistration, amended prior returns and reclassification of older purchases require a separate calculation. A marked acquisition appears on line 47 without adding a second deduction.

## Tests

[December HTTP, XSD and workbook](../../../../../tests/feature/vat_settlement_test.go) · [Annual and provisional deductions](../../../../../support/tax/countries/cz/vat/return_totals_test.go) · [Browser form](../../../../../tests/e2e/tests/vat-statements.spec.ts)

[car_deduction_test.go](../../../../../tests/feature/car_deduction_test.go) · [proportional_test.go](../../../../../support/tax/countries/cz/vat/proportional_test.go) · [vat.spec.ts](../../../../../tests/e2e/tests/vat.spec.ts)
