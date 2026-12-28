# DOC-26 · VAT balance after advances

[Register](../../README.md) · [Shared / payments](../../documents.md)

**Verification status** Verified

**Last verified** 28 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Show the remaining taxable base and tax per rate.

## Legal basis

**Scope** Czech VAT applied to one identified 2024 or 2027 transition supply and supported ordinary rate groups, including refusal of ambiguous multi-line transition invoices. The review covers monetary allocation, not unit descriptions on grouped export lines.

[VAT Act, 2026 wording](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101), § 37a(1–3), and [GFŘ settlement examples 2–3](https://financnisprava.gov.cz/assets/cs/prilohy/d-seznam-dani/INFORMACE-GFR_k_par37a_ZDPH-zaklad_dane_pri_zmene_sazeb.pdf#page=3). In the 2024 examples one net supply moved from 15% or 10% to 12%. The app and ISDOC now agree on 168,000 due for example 2 and a 167,000 refund for example 3. Advance rows do not identify individual supplies. When a 12% invoice is issued against the old reduced rates, the app rejects multiple lines and inconsistent historical groups before any tax document is claimed. The issuer must separate supplies and establish the allocation.

From 1 January 2027 [Act 180/2026 Sb., § 32 point 13](https://www.zakonyprolidi.cz/cs/2026-180) moves the serving of non-alcoholic drinks in catering, annex 2 item 56, from 21% to 12%. Serving alcoholic drinks under Act 65/2017 Sb. stays at 21%. Drinking water and the selected drinks were already at 12%. [Its § 33(1)](https://www.zakonyprolidi.cz/cs/2026-180) keeps the earlier wording for tax liabilities that arose before 2027, so an advance received in 2026 keeps 21%. [§ 37a as effective from 1 January 2027](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20270101#p37a) is unchanged. A positive difference takes 12% and the exchange rate of the supply date. A negative difference takes 21% and the exchange rate of the advance. The app treats a 21% advance row as the former rate only when the supply date is in 2027 or later, the invoice has one 12% line and the linked advance was received before 2027. The receipt date comes from the tax document, otherwise its issue date. Advances received in 2027 and supplies dated before 2027 stay ordinary rate groups. On an invoice with several lines the advance settles the lines at its own rate, as ordinary rate groups do. If a 12% line is present and the advance exceeds the lines at its rate, the invoice is refused, because the rows do not show which 12% line the rest paid for. A mixed-rate advance or a 12% advance received before the 21% one is refused too, because the split places only one former-rate group that precedes every 12% advance.

## Current implementation

[Former rates](../../../../support/documents/rate_change.go#L24), [rate_change.go line 34](../../../../support/documents/rate_change.go#L34), [allocations.go line 116](../../../../support/tax/documents/allocations.go#L116)

[Combined summary](../../../../support/documents/calculate.go#L89)

[Settlement validation](../../../../actions/invoice_settlements.go#L224) · [Issuance](../../../../actions/invoice_build.go#L259) · [Receipt date](../../../../models/invoice.go#L61)

## Formula and rounding

For a single positive Czech line at 12% from 2024, allocate the agreed amount first to the preceding advances at a former rate: 10% or 15% received before 2024, or 21% received before 2027 for a supply from 2027. Compare net bases for net prices and gross amounts for inclusive prices. Cap the historical portion at the billed amount. Split the quantity where it gives the exact amount, otherwise split by monetary portions. GOBL calculates the remaining part at 12%. The app returns one line summary. Then subtract each advance base and VAT from matching billed groups and sort by descending rate. The calculation preview retains unrelated rate groups. The issuance guard checks that the historical rate was allocated before saving a settlement involving the 12% transition.

## Expected calculation and worked example

A 21% group with 1,000 base and 210 VAT less an advance of 400 base and 84 VAT leaves 600 and 126.

Drinks served for 1,000 net at 12% in January 2027 after a December 2026 advance of 500 plus 105 VAT at 21%: 500 keeps 21% and 105 VAT, and 500 at 12% adds 60. The invoice shows 165 VAT and 560 due. Before this change it showed 120 VAT and 515 due. For 400 net the difference is −100 at 21%, so 21 VAT is refunded and 121 is due back.

## Edge cases

Check that an advance without tax rows creates no separate breakdown.

## Tests

[czech_vat_regression_test.go line 15](../../../../support/documents/czech_vat_regression_test.go#L15), [czech_vat_regression_test.go line 135](../../../../support/documents/czech_vat_regression_test.go#L135), [allocations_test.go line 142](../../../../support/tax/documents/allocations_test.go#L142).

[Scenario review](../../../../docs/calculations/document-audit.md) · 24 December 2026

[Supply date and complete advance history](../../../../support/documents/czech_vat_regression_test.go#L222) cover a pre-transition supply invoiced later and unrelated rates after a fully covered first band. The full sequence must contain a single historic rate followed only by the current rate.

[Gross and quantity scenarios](../../../../support/documents/czech_vat_regression_test.go#L254) include 227 gross with 115 advanced at 15%, leaving 112 including 12 VAT.

[Ambiguous transition and supported two-unit settlement](../../../../tests/feature/document_amounts_regression_test.go#L149) for 2024 and 2027.

[2027 drinks](../../../../support/documents/czech_vat_regression_test.go#L48) cover both differences, exact coverage, several and mixed advances, a VAT-inclusive price and both boundary dates. [EUR](../../../../support/documents/czech_vat_regression_test.go#L166) keeps the advance exchange rate. [January 2027 filings](../../../../tests/feature/vat_statements_test.go#L100) check the invoice, ISDOC, printed page, control statement and both returns. [Refusals](../../../../tests/feature/document_amounts_regression_test.go#L169) cover a mixed-rate advance and a 12% advance before the 21% one, next to an accepted 21% then 12% order. [Ordinary 21% services beside a 12% line](../../../../tests/feature/document_amounts_regression_test.go#L192) settle per rate and are refused one haléř below the advance.
