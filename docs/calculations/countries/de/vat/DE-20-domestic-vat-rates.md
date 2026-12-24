# DE-20 · Domestic VAT rates

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026

## Purpose

Calculate German VAT on a domestic net-priced line with a known tax classification.

## Legal basis

[UStG § 12](https://www.gesetze-im-internet.de/ustg_1980/__12.html)(1) and (2) set a standard rate of 19% and a reduced rate of 7% for qualifying supplies. [UStG § 10](https://www.gesetze-im-internet.de/ustg_1980/__10.html)(1) excludes VAT from the consideration used as the basis. Scope covers these two rates for December 2026.

## Current implementation

[settings.go](../../../../../actions/settings.go) · [regimes.go](../../../../../support/tax/regimes/regimes.go) · [gobl.go](../../../../../support/documents/gobl.go) · [calculate.go](../../../../../support/documents/calculate.go) · [documents.go](../../../../../support/tax/documents/documents.go)

## Formula and rounding

Settings request the GOBL rates for the issuer and current calendar date. The first offered rate supplies the initial default. The invoice uses the selected line percentage. With VAT enabled and no discount or reverse charge, GOBL computes VAT from the net price times quantity at that percentage, then adds VAT to the net amount. See [cent rounding](DE-21-vat-cent-rounding.md).

## Expected calculation and worked example

One unit at EUR 100 net yields EUR 119 at 19% or EUR 107 at 7%.

## Edge cases

The operator determines eligibility for a reduced rate. A current list of choices cannot establish the historical rate of a backdated supply. The check excludes special zero-rated supplies under § 12(3), proportional discounts and advances.

## Tests

[german_vat_test.go](../../../../../support/documents/german_vat_test.go) covers both German rates. The [issuer and currency matrix](../../../../../support/documents/bridge_test.go) checks the standard-rate amount across currencies.
