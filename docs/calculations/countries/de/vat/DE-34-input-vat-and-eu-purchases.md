# DE-34 · Input VAT and EU purchases

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Partial

**Last verified** 24 December 2026 for ordinary domestic and declared intra-EU purchases in 2026

**Code reviewed** 24 December 2026

## Purpose

Separate tax due on self-assessed purchases from the deductible share.

## Legal basis

[UStG § 15](https://www.gesetze-im-internet.de/ustg_1980/__15.html), [§ 13](https://www.gesetze-im-internet.de/ustg_1980/__13.html), [§ 13b](https://www.gesetze-im-internet.de/ustg_1980/__13b.html) and the [2026 form](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Umsatzsteuer/2025-12-29-vordruckmuster-USt-voranmeldung-2026.pdf?__blob=publicationFile&v=2) distinguish ordinary purchases, acquisitions and services.

## Current implementation

[Worksheet](../../../../../support/tax/countries/de/vatreport/report.go) · [Account and dates](../../../../../actions/german_vat.go) · [Purchase entry](../../../../../actions/expenses.go) · [Purchase field](../../../../../models/expense.go) · [Migration](../../../../../database/migrations/2026_12_24_000027_classify_eu_purchases.go) · [Edit](../../../../../actions/expense_changes.go) · [Prefill](../../../../../actions/expense_prefills.go) · [Editor](../../../../../resources/js/features/expenses/components/expense-form.tsx) · [Deduction](../../../../../resources/js/features/vat-reporting/components/expense-vat-fields.tsx) · [Types](../../../../../resources/js/types/expenses.ts)

[Recurring expense schema](../../../../../database/migrations/2026_12_24_000028_classify_recurring_eu_purchases.go) · [Template](../../../../../models/expense_generator.go) · [Create and run](../../../../../actions/expense_generators.go) · [Edit](../../../../../actions/expense_generator_values.go) · [Partial updates](../../../../../actions/generator_changes.go) · [Recurring editor](../../../../../resources/js/features/expenses/components/recurring-expense-form.tsx) · [Template values](../../../../../resources/js/types/expense-generators.ts)

## Formula and rounding

For domestic input use the later of supply and receipt, with issue as supply fallback. Apply the declared percentage to stored VAT, rounding half away from zero to cents. Include in 66. For declared EU goods use invoice issue, bounded by acquisition and the following month end. Use 89 or 93 and deductible VAT in 61. For declared EU services use supply, with 46, 47 and 67. Self-assessment keeps the entire tax due even when only part is deductible.

## Expected calculation and worked example

An acquisition and a service, each EUR 100 at 19%, create EUR 38 output tax. A declared 50% deduction contributes EUR 9.50 in each of 61 and 67. Net liability is EUR 19.

## Edge cases

Recurring expenses retain the selected EU classification and deduction percentage. Existing templates start unclassified. Review them before the next run. Changes apply to subsequent expenses. Review missing receipt dates or deductions. A missing percentage previews 100%. Enter zero for ineligible input. Verify the supplier invoice, entitlement, business use and relevant tax point. Unclassified reverse charge and foreign charged tax need manual review. Advance input, special goods and subsequent adjustments require separate assessment.

## Tests

[Recurring service after editing](../../../../../tests/feature/expense_generators_test.go) · [PostgreSQL examples](../../../../../tests/feature/german_vat_report_test.go) · [Thresholds, timing and corrections](../../../../../support/tax/countries/de/vatreport/report_test.go)
