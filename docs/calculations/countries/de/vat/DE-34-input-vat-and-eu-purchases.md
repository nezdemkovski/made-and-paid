# DE-34 · Input VAT and EU purchases

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Partial

**Last verified** 24 December 2026 for ordinary domestic and declared intra-EU purchases in 2026

**Code reviewed** 27 December 2026

## Purpose

Separate tax due on self-assessed purchases from the deductible share.

## Legal basis

[UStG § 15](https://www.gesetze-im-internet.de/ustg_1980/__15.html), [§ 13](https://www.gesetze-im-internet.de/ustg_1980/__13.html), [§ 13b](https://www.gesetze-im-internet.de/ustg_1980/__13b.html) and the [2026 form](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Umsatzsteuer/2025-12-29-vordruckmuster-USt-voranmeldung-2026.pdf?__blob=publicationFile&v=2) distinguish ordinary purchases, acquisitions and services.

## Current implementation

[Worksheet](../../../../../support/tax/countries/de/vatreport/report.go) · [Account and dates](../../../../../actions/german_vat.go) · [Expense defaults](../../../../../actions/document_forms.go) · [Purchase entry](../../../../../actions/expenses.go) · [Purchase field](../../../../../models/expense.go) · [Migration](../../../../../database/migrations/2026_12_24_000027_classify_eu_purchases.go) · [Edit](../../../../../actions/expense_changes.go) · [Prefill](../../../../../actions/expense_prefills.go) · [Editor](../../../../../resources/js/features/expenses/components/expense-form.tsx) · [Deduction](../../../../../resources/js/features/vat-reporting/components/expense-vat-fields.tsx) · [Types](../../../../../resources/js/types/expenses.ts)

[Recurring expense schema](../../../../../database/migrations/2026_12_24_000028_classify_recurring_eu_purchases.go) · [Template](../../../../../models/expense_generator.go) · [Create and run](../../../../../actions/expense_generators.go) · [Edit](../../../../../actions/expense_generator_values.go) · [Partial updates](../../../../../actions/generator_changes.go) · [Recurring editor](../../../../../resources/js/features/expenses/components/recurring-expense-form.tsx) · [Template values](../../../../../resources/js/types/expense-generators.ts)

[Purchase tax allocation](../../../../../support/tax/countries/de/vatreport/purchases.go) · [Domestic input review](../../../../../support/tax/countries/de/accounting/input_vat.go) · [Advance allocation](../../../../../support/tax/countries/de/vatreport/sales.go)

## Formula and rounding

For charged tax, require a German supplier country and recorded payer status for automatic inclusion. A foreign or unknown supplier country sends the transaction for review across UStVA, DATEV and EÜR. This conservative screening rule cannot establish the legal place of supply or the right to deduct. It does not apply to classified self-assessed purchases. For domestic input use the later of supply and receipt, with issue as supply fallback. Apply the declared percentage to stored VAT, rounding half away from zero to cents. Include in 66. For declared EU goods use invoice issue, bounded by acquisition and the following month end. Use 89 or 93 and deductible VAT in 61. For declared EU services use 46, 47 and 67. Recognise advances at payment under the recipient simplification in [UStAE 13b.12](https://usth.bundesfinanzministerium.de/usth/2024/A-Umsatzsteuergesetz/IV-Steuer-und-Vorsteuer/Paragraf-13b/inhalt.html) implementing § 13b(4) sentence 2. Split the remaining portion at supply. For each purchase sum recognised tax across supported bands on each date. Apply the declared percentage to the cumulative tax, round to cents and subtract the preceding rounded deduction. Include earlier dates before filtering to the reporting period. This allocation convention keeps monthly and quarterly credits consistent. The statute governs timing and entitlement, leaving this rounding implementation as a product choice. Goods retain the acquisition timing. The [BMF 2026 instructions](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Umsatzsteuer/2025-12-29-muster-USt-erklaerung-2026.pdf?__blob=publicationFile&v=5#page=16) explain liability for small businesses. Their worksheet keeps declared recipient tax due without ordinary sales or input deduction. Self-assessment keeps the entire tax due even when only part is deductible.

For a foreign EU service, allocate the advance in the original currency. Divide its base and tax by the payment month's BMF quote. Subtract the allocated foreign amounts from the full band before multiplying the remainder by the expense's stored EUR rate at supply. Round each conversion half away from zero to cents. A missing rate on a foreign balance triggers review and excludes that balance. [UStG § 16(6)](https://www.gesetze-im-internet.de/ustg_1980/__16.html) sets the monthly conversion rule. Check authorised daily rates and differences between payment and supplier receipt months separately.

## Expected calculation and worked example

An acquisition and a service, each EUR 100 at 19%, create EUR 38 output tax. A declared 50% deduction contributes EUR 9.50 in each of 61 and 67. Net liability is EUR 19. A EUR 40 January advance on a EUR 100 February service at 19% creates EUR 7.60 and EUR 11.40 tax due respectively. For a small business both amounts remain payable. A EUR 10 service with a EUR 5 January advance, February supply and 50% deductible share yields EUR 0.95 tax on each date. January deducts EUR 0.48. February deducts EUR 0.95 less EUR 0.48, or EUR 0.47. The quarter deducts EUR 0.95.

An Austrian supplier charges USD 82.76 for a February 2026 service. The German recipient self-assesses USD 15.72 at [19%](https://www.gesetze-im-internet.de/ustg_1980/__12.html) and claims no deduction. A USD 41.38 advance paid and received in January splits the base and tax equally. At the [BMF rates](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Umsatzsteuer/Umsatzsteuer-Umrechnungskurse/2026-11-02-umsatzsteuer-umrechnungskurse-2026.pdf?__blob=publicationFile&v=4#page=3) of 1.1738 and 1.1824 USD per EUR, the January source shows EUR 35.25 base and EUR 6.70 tax. February shows EUR 35.00 and EUR 6.65.

## Edge cases

A recorded expense keeps the VAT status saved with the purchase. An owner who stops charging VAT can still edit the description of an earlier purchase with a 50% deduction. New expenses and drafts use the current VAT status.

A later change to VAT payer status cannot create an input credit on an expense captured under the small business regime. The purchase-only view warns when regular VAT documents are present. Review those periods separately, including sales and deductions. Recurring expenses retain the selected EU classification and deduction percentage. Existing templates start unclassified. Review them before the next run. Changes apply to subsequent expenses. Review missing receipt dates or deductions. For normal VAT payers a missing percentage previews 100%. Enter zero for ineligible input. Verify the supplier invoice, entitlement, business use and relevant tax point. Unclassified reverse charge and foreign charged tax need manual review. Advance input, special goods and subsequent adjustments require separate assessment.

## Tests

[Small business worksheet](../../../../../tests/feature/accounting_reports_test.go) · [Expense and mobile workflows](../../../../../tests/e2e/tests/accounting.spec.ts) · [Recurring service after editing](../../../../../tests/feature/expense_generators_test.go) · [PostgreSQL examples](../../../../../tests/feature/german_vat_report_test.go) · [Thresholds, timing and corrections](../../../../../support/tax/countries/de/vatreport/report_test.go)
