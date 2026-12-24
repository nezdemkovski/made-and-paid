# SUP-50 · ISDOC local totals after advances

[Register](../../../README.md) · [Czechia / isdoc](../../../support.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` and the working tree

## Purpose

Combine historical advance values with the local settlement value.

## Legal basis

**Scope** ISDOC 6.0.2

[ISDOC A.6](https://isdoc.cz/6.0.2/doc/isdoc.html) requires gross billed less gross claimed to equal the gross difference. Then add rounding and subtract untaxed deposits to obtain payable. At 21% on the example’s local bases, 2,976.60 billed less 1,161.60 claimed gives 1,815.00 due before rounding and deposits. This verifies the reconciliation identity for a matched taxed advance. Correct tagging and historical rates are inputs.

See [TAX-45](TAX-45-isdoc-amount-payable.md).

For a changed rate on one foreign supply the XML reconciles 5,560 billed less 2,760 claimed to 2,800 payable. See [czech_vat_regression_test.go line 118](../../../../../support/documents/czech_vat_regression_test.go#L118).

## Current implementation

[amounts.go](../../../../../support/tax/countries/cz/isdoc/amounts.go#L149)

## Formula and rounding

With foreign advances and a nonzero claimed base, rebuild each local billed base and VAT as claimed local amount + local settlement. Without explicit advances, only GOBL records tagged as deposits increase the paid-deposit amount.

## Expected calculation and worked example

A EUR 100 net sale with 40 advanced at 24 and 60 settled at 25 gives 960 + 1,500 = 2,460 CZK local billed base.

## Edge cases

Check that ordinary payment records do not become paid deposits when explicit advances are absent.

## Tests

[Scenario review](../../../document-audit.md#isdoc-602-protocol-review) · 24 December 2026

Related scenarios: [test](../../../../../support/tax/countries/cz/isdoc/invoice_test.go#L195).
