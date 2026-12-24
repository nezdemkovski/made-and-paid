# REP-21 · VAT turnover by place of supply and eligibility

[Register](../../../README.md) · [Czechia / vat](../../../cz.md)

**Verification status** Verified

**Last verified** 24 December 2026

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Separate turnover confirmed by the issuer from an estimate for invoices still awaiting review.

## Legal basis

**Scope** 2026 classification under the calendar-year regime introduced in 2025.

[Czech VAT Act § 4a](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p4a) covers Czech-place taxable supplies, qualifying small-enterprise supplies, exemptions with deduction rights and certain other exempt supplies subject to the occasional ancillary activity exception. Check §§ 54–56a and the real-estate case under § 62 before including exempt transactions without deduction rights. Reverse charge alone does not determine the place of supply. For example, [§ 10](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p10) locates accommodation where the property is situated, even for a customer based elsewhere.

## Current implementation

[Adjustment availability](../../../../../actions/report_turnover.go) · [Report fields](../../../../../actions/reports.go) · [Report contract](../../../../../resources/js/types/reports.ts)

[TurnoverGroups](../../../../../support/reportquery/turnover.go#L17) aggregates local amounts and counts documents by classification, reverse charge and foreign customer flag. [Turnover](../../../../../support/tax/reports/turnover.go#L43), [list filters](../../../../../actions/report_turnover.go#L99) and [report presentation](../../../../../resources/js/features/vat-threshold/components/turnover-box.tsx#L139) distinguish classified amounts from pending review.

[Mixed-document storage](../../../../../database/migrations/2026_12_24_000018_mixed_turnover.go) · [Invoice values](../../../../../actions/invoices.go) · [Validation](../../../../../actions/invoice_build.go) · [Patch](../../../../../actions/document_changes.go) · [Local amount](../../../../../models/invoice.go) · [Form](../../../../../resources/js/features/invoices/components/invoice-form.tsx) · [Submission](../../../../../resources/js/features/invoices/lib/invoice-values.ts)

For a CZK 1,000 sale including 350.01 and a −200 correction including −50.02, the source subtotal is 800 and the contribution is 299.99. Removing the classification clears the amount.

The [adjustment editor](WEB-29-turnover-threshold-controls.md) is available on eligible current-period lists. The flag controls editing and leaves the classification and aggregation of invoices unchanged.

## Formula and rounding

- Confirmed = annual adjustment plus the eligible parts of signed subtotals marked `domestic_included`, including domestic reverse charge. Both `domestic_excluded` and `outside_cz` contribute zero.
- Unreviewed = all unclassified amounts, including reverse charge. Count documents independently so offsetting corrections remain visible.
- Provisional = only unclassified amounts without reverse charge. Amount for the gauge and current-period list = confirmed + provisional. Round monetary totals to two decimals after summation.
- Foreign-customer amounts without reverse charge are a separate diagnostic. They do not determine confirmed turnover.

## Expected calculation and worked example

Confirmed domestic reverse charge of CZK 600 and Czech accommodation for a German customer of CZK 250 give CZK 850 confirmed. A CZK 200,000 excluded domestic asset disposal and CZK 10,000 outside Czechia add zero. Pending ordinary and reverse-charge documents of CZK 125 and CZK 70 give CZK 195 awaiting review. Only CZK 125 enters the estimate, which totals CZK 975.

## Edge cases

The issuer supplies the legal decision and the signed local net amount for a mixed document. A blank included amount uses the full net subtotal. The amount must have the same sign as the document and cannot exceed its absolute subtotal. For offsetting components outside that range, use separate documents or reconcile the annual difference with supporting evidence. Only the confirmed computation for supplied classifications has been verified. The provisional convention can include ineligible sales and omit eligible reverse charge. Neither a cleared review queue nor an empty ledger establishes the absence of a registration obligation. See [REP-20](REP-20-annual-vat-turnover-source.md) for missing transactions and timing.

## Tests

[Signed amounts, pending groups and limit](../../../../../support/tax/reports/turnover_test.go#L35) · [PostgreSQL and drill-down lists](../../../../../tests/feature/reports_test.go#L637) · [Browser classification and recalculation](../../../../../tests/e2e/tests/reports.spec.ts#L295)

[Signed sales and corrections](../../../../../tests/feature/reports_test.go) · [Precision and state changes](../../../../../tests/feature/api_invoices_test.go) · [Grouped totals](../../../../../support/tax/reports/turnover_test.go) · [Browser](../../../../../tests/e2e/tests/reports.spec.ts)
