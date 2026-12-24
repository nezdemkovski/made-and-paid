# DOC-26 · VAT balance after advances

[Register](../../README.md) · [Shared / payments](../../documents.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Show the remaining taxable base and tax per rate.

## Legal basis

**Scope** Czech VAT applied to one identified 2024 transition supply and supported ordinary rate groups, including refusal of ambiguous multi-line transition invoices. The review covers monetary allocation, not unit descriptions on grouped export lines.

[VAT Act, 2026 wording](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101), § 37a(1–3), and [GFŘ settlement examples 2–3](https://financnisprava.gov.cz/assets/cs/prilohy/d-seznam-dani/INFORMACE-GFR_k_par37a_ZDPH-zaklad_dane_pri_zmene_sazeb.pdf#page=3). In the 2024 examples one net supply moved from 15% or 10% to 12%. The app and ISDOC now agree on 168,000 due for example 2 and a 167,000 refund for example 3. Advance rows do not identify individual supplies. When a 12% invoice is issued against the old reduced rates, the app rejects multiple lines and inconsistent historical groups before any tax document is claimed. The issuer must separate supplies and establish the allocation.

## Current implementation

[rate_change.go line 9](../../../../support/documents/rate_change.go#L9), [allocations.go line 116](../../../../support/tax/documents/allocations.go#L116)

[Combined summary](../../../../support/documents/calculate.go#L89)

[Settlement validation](../../../../actions/invoice_settlements.go) · [Issuance](../../../../actions/invoice_build.go#L259) · [Receipt date](../../../../models/invoice.go#L61)

## Formula and rounding

For a single positive Czech line at 12% from 2024, allocate the agreed amount first to the preceding 10% or 15% advances. Compare net bases for net prices and gross amounts for inclusive prices. Cap the historical portion at the billed amount. Split the quantity where it gives the exact amount, otherwise split by monetary portions. GOBL calculates the remaining part at 12%. The app returns one line summary. Then subtract each advance base and VAT from matching billed groups and sort by descending rate. The calculation preview retains unrelated rate groups. The issuance guard checks that the historical rate was allocated before saving a settlement involving the 12% transition.

## Expected calculation and worked example

A 21% group with 1,000 base and 210 VAT less an advance of 400 base and 84 VAT leaves 600 and 126.

## Edge cases

Check that an advance without tax rows creates no separate breakdown.

## Tests

[czech_vat_regression_test.go line 15](../../../../support/documents/czech_vat_regression_test.go#L15), [czech_vat_regression_test.go line 87](../../../../support/documents/czech_vat_regression_test.go#L87), [allocations_test.go line 142](../../../../support/tax/documents/allocations_test.go#L142).

[Scenario review](../../../../docs/calculations/document-audit.md) · 24 December 2026

[Supply date and complete advance history](../../../../support/documents/czech_vat_regression_test.go#L162) cover a pre-transition supply invoiced later and unrelated rates after a fully covered first band. The full sequence must contain a single historic rate followed only by the current rate.

[Gross and quantity scenarios](../../../../support/documents/czech_vat_regression_test.go#L194) include 227 gross with 115 advanced at 15%, leaving 112 including 12 VAT.

[Ambiguous transition and supported two-unit settlement](../../../../tests/feature/document_amounts_regression_test.go#L149).
