# TAX-45 · ISDOC amount payable

[Register](../../../README.md) · [Czechia / isdoc](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` and the working tree

## Purpose

Reconcile gross invoiced amounts, advances, rounding and deposits.

## Legal basis

**Scope** ISDOC 6.0.2

[ISDOC A.6, equations 1 and 2](https://isdoc.cz/6.0.2/doc/isdoc.html).

[writeTotals](../../../../../support/tax/countries/cz/isdoc/amounts.go#L211) subtracts claimed gross from billed gross, adds rounding and subtracts untaxed deposits. 1,210 − 605 + 0.20 − 100 = 505.20. [Ordinary payments](../../../../../tests/feature/invoice_exports_test.go#L142) do not become deposits. This verifies the equation only.

With a 10% discount, taxable advance of 60.50 and payment adjustment of −0.20, ISDOC reports 149.00 due. See [czech_vat_matrix_test.go line 61](../../../../../support/documents/czech_vat_matrix_test.go#L61).

## Current implementation

[writeTotals](../../../../../support/tax/countries/cz/isdoc/amounts.go#L211)

## Formula and rounding

Payable = billed gross − claimed gross + rounding − deposits. Ordinary payments do not reduce it.

## Expected calculation and worked example

Gross 1,210 less claimed gross 242 plus rounding 0.50 less deposits 100 leaves 868.50 payable.

## Edge cases

Check that an ordinary payment does not reduce the exported payable.

## Tests

[Scenario review](../../../document-audit.md#isdoc-602-protocol-review) · 24 December 2026

Related scenarios: [test](../../../../../support/tax/countries/cz/isdoc/isdoc_test.go#L85), [Ordinary payments](../../../../../tests/feature/invoice_exports_test.go#L142).
