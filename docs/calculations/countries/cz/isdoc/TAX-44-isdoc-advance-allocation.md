# TAX-44 · ISDOC advance allocation

[Register](../../../README.md) · [Czechia / isdoc](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Keep deposits and tax-bearing advances separate in the export.

## Legal basis

**Scope** ISDOC 6.0.2

[ISDOC A.6 and foreign currency requirements](https://isdoc.cz/6.0.2/doc/isdoc.html) distinguish taxed advances, untaxed deposits and monetary differences.

[documentMoney](../../../../../support/tax/countries/cz/isdoc/amounts.go#L88) groups by rate, assigns residual base to 0%, treats advances without tax rows as deposits and subtracts each taxed advance’s residual from rounding. An advance of 121.01 with 100 base and 21 tax reduces rounding by 0.01.

Under [A.6](https://isdoc.cz/6.0.2/doc/isdoc.html), a billed gross of 242 less 121 claimed leaves 121. With a −0.01 rounding adjustment and a separate untaxed deposit of 20, payable is 100.99. The balance reconciles, but the absence of tax rows alone does not establish that the source payment was untaxed.

**Review on 23 December 2026** · [The settlement adapter](../../../../../actions/invoice_settlements.go#L132) carries actual tax-document rows and [keeps only the uncovered pro forma payment](../../../../../actions/invoice_settlements.go#L92) as an untaxed deposit. [Conversion](../../../../../support/documents/advances.go#L20) preserves the paired local rows. In a direct XSD-validated export, 1,210 gross less 121 claimed, a −0.01 residual and 20 untaxed yielded 1,068.99 payable. The [foreign settlement test](../../../../../support/tax/countries/cz/isdoc/isdoc_test.go#L140) also passed. With a 24 historical rate and 25 settlement rate, EUR 1,059 payable reconciled to CZK 26,475. These checks cover allocation of the supplied rows and the exporter’s payable identities. Whether the original payment should have attracted tax depends on the underlying supply.

For the two GFŘ transition cases the writer receives allocated rate groups and exports 168,000 and −167,000 payable. See [czech_vat_regression_test.go line 15](../../../../../support/documents/czech_vat_regression_test.go#L15).

## Current implementation

[documentMoney](../../../../../support/tax/countries/cz/isdoc/amounts.go#L88)

## Formula and rounding

Group bases and tax by rate in both currencies. Put unmatched base in the 0% group. An advance without rows counts as an untaxed deposit. For advances with rows, group the claims by rate and subtract any residual from rounding. For foreign documents prefer supplied local claim rows and rebuild local billed values as claimed plus the converted balance for groups with a nonzero claimed base in document currency. With no supplied advances, count only embedded payment advances marked as deposits.

## Expected calculation and worked example

An advance of 121.01 with a 100 base and 21 tax claims 121 gross and reduces an initially zero rounding adjustment to −0.01.

## Edge cases

Check an advance without tax rows, which counts as a deposit instead.

## Tests

[Scenario review](../../../document-audit.md#isdoc-602-protocol-review) · 24 December 2026

Related scenarios: [test](../../../../../support/tax/countries/cz/isdoc/isdoc_test.go#L140).
