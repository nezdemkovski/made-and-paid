# TAX-02 · Income and expense recognition

[Register](../../../README.md) · [Czechia / income tax](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026, for the covered cases only

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Put business income and deductible costs in the selected accounting period.

## Legal basis

**Scope** 2025–27, with the supplied eligibility and payment data

[Accounting Act § 3(1)](https://www.zakonyprolidi.cz/cs/1991-563#p3) requires recognition in the relevant period when known. [ITA § 23](https://www.zakonyprolidi.cz/cs/1992-586#p23) starts with accounting profit or the receipts and expenditure difference, subject to tax adjustments.

## Current implementation

[Ledger](../../../../../actions/taxes.go#L348) · [Accrual](../../../../../support/tax/countries/cz/incometax/earnings.go#L24) · [Adjustment month](../../../../../models/tax.go#L191)

## Formula and rounding

Use payments for cash records and issued documents for double entry. Exclude deductible input VAT. Use the [declared business cost](../../../shared/reports/REP-03-reportable-expenses.md) for a mixed-use expense. Apply [cash conversion corrections](../../../shared/reports/REP-05-cash-receipts-and-payments.md) separately from accrual adjustments. For double entry only, add the signed revenue and expense adjustments separately to the ledger amounts before calculating profit. The annual projection always includes these adjustments. The current snapshot includes them from the declared month, or immediately if no month is specified.

## Expected calculation and worked example

A December 2025 service invoiced in January 2026 for 1,000 with a January cost invoice of 200 originally falls into 2026. Enter +1,000 revenue and +200 costs for 2025 and reverse both in 2026. Profit moves to 800 for 2025 and zero for 2026.

## Edge cases

The verified estimate uses the supplied period reconciliation. The app cannot infer the performance period or post a corresponding adjustment in another year. Review both years against the books. An invoice tax point alone cannot settle this question.

## Tests

[Direct calculation](../../../../../support/tax/countries/cz/incometax/income_scenarios_test.go#L119) · [HTTP workflow](../../../../../tests/feature/income_estimate_test.go#L75) · [Before and after recognition](../../../../../tests/feature/income_estimate_test.go#L99) · [Annual projection](../../../../../support/tax/countries/cz/incometax/income_scenarios_test.go#L178)
