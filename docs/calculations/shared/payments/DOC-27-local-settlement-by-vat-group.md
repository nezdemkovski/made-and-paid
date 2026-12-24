# DOC-27 · Local settlement by VAT group

[Register](../../README.md) · [Shared / payments](../../documents.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Use historical or current rates for the applicable share of the settlement.

## Legal basis

**Scope** Czech VAT allocation for identifiable receipt dates and quotes, including rejection of ambiguous same-day refunds at issuance. Reconciliation of historical data missing its original dates remains outside this calculation.

[VAT Act, 2026 wording](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101), § 37a(1–3), and [GFŘ settlement examples 2–3](https://financnisprava.gov.cz/assets/cs/prilohy/d-seznam-dani/INFORMACE-GFR_k_par37a_ZDPH-zaklad_dane_pri_zmene_sazeb.pdf#page=3). A positive difference takes the supply-date rates. A refund unwinds the most recently paid excess at the corresponding historical rates. The application stores dates without intraday payment times. Order by tax point, then by document ID for equal days. A missing tax point falls back to payment day and then issue day. New settlements retain the receipt date. If the refunded VAT group contains two different quotes on the same day, reject issuance before claiming either payment. The 2024 single-supply test uses EUR 200 at 12% after EUR 100 at 15% and a quote of 24. A supply quote of 25 leaves CZK 2,500 base and 300 tax. For the transition guard, see [DOC-26](DOC-26-vat-balance-after-advances.md).

## Current implementation

[advances.go line 52](../../../../support/documents/advances.go#L52), [localcurrency.go line 19](../../../../support/tax/countries/cz/localcurrency/localcurrency.go#L19)

[Advance order](../../../../actions/invoice_settlements.go)

[Settlement validation](../../../../actions/invoice_settlements.go) · [Issuance](../../../../actions/invoice_build.go#L259) · [Receipt date](../../../../models/invoice.go#L61)

## Formula and rounding

Group balances by VAT rate after any eligible Czech transition split. For a positive foreign balance convert at the invoice quote. For a negative balance reverse matching payments in reverse order. A full reversal reuses historical local amounts. Partial gross reversals split VAT after converting the gross. Without a local adapter subtract the saved local rows.

## Expected calculation and worked example

A Czech EUR 100 net sale less EUR 40 net advanced leaves EUR 60. At the final rate of 25 this gives CZK 1,500 base and 315 VAT at 21%.

## Edge cases

A 150 net refund reverses 100 at 24 and 50 at 23. At 21% this reverses CZK 3,550 base and 745.50 tax. The order of receipts within one day cannot be inferred from dates alone.

## Tests

[czech_vat_regression_test.go line 118](../../../../support/documents/czech_vat_regression_test.go#L118), [settlement_test.go line 58](../../../../support/tax/countries/cz/localcurrency/settlement_test.go#L58).

[Scenario review](../../../../docs/calculations/document-audit.md) · 24 December 2026

[Reverse allocation by quote](../../../../support/tax/countries/cz/localcurrency/settlement_test.go#L15).

[Conflicting same-day quotes prevent a refund without blocking a positive balance](../../../../tests/feature/document_amounts_regression_test.go#L161).
