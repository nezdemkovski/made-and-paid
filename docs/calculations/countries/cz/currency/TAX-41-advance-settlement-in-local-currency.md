# TAX-41 · Advance settlement in local currency

[Register](../../../README.md) · [Czechia / currency](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` and the working tree

## Purpose

Reverse amounts using the relevant advance rates before applying the invoice rate.

## Legal basis

**Scope** Czech VAT, December 2026 review including historical examples where stated

[VAT Act, 2026 wording](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101), § 37a(1–3), and [GFŘ settlement examples 2–3](https://financnisprava.gov.cz/assets/cs/prilohy/d-seznam-dani/INFORMACE-GFR_k_par37a_ZDPH-zaklad_dane_pri_zmene_sazeb.pdf#page=3). A positive difference takes the supply-date rates. A refund unwinds the most recently paid excess at the corresponding historical rates. The application stores dates without intraday payment times. Ties use the document ID. A missing payment date falls back to the issue date. Both advance selection paths were tested by editing the first issue date past the second payment. The saved order still follows payment dates. For EUR 50 excess at the last quote of 25 the refund base is CZK −1,250 and tax −262.50. Existing snapshots are not reordered on read.

## Current implementation

[invoice_settlements.go line 64](../../../../../actions/invoice_settlements.go#L68), [invoice_settlements.go line 107](../../../../../actions/invoice_settlements.go#L111), [localcurrency.go line 19](../../../../../support/tax/countries/cz/localcurrency/localcurrency.go#L19)

## Formula and rounding

Use payment date then ID for newly selected advances. Walk matching rows backwards for a negative balance, using stored local amounts on full reversal and the historical quote on a partial reversal. For VAT-inclusive prices split the converted gross. Convert other balances at the supply quote. A missing required quote is an error.

## Expected calculation and worked example

A refund of EUR 20 against a EUR 100 advance at 25 CZK per euro gives a −500 base and −105 VAT at 21%, even if the invoice rate is 26.

## Edge cases

Check a full reversal with stored local tax differing by one cent from recomputation.

## Tests

[invoice_payment_order_test.go line 5](../../../../../tests/feature/invoice_payment_order_test.go#L5), [czech_vat_matrix_test.go line 108](../../../../../support/documents/czech_vat_matrix_test.go#L108), [settlement_test.go line 58](../../../../../support/tax/countries/cz/localcurrency/settlement_test.go#L58).

[Scenario review](../../../../../docs/calculations/document-audit.md) · 24 December 2026
