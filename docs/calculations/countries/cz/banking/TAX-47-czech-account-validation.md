# TAX-47 · Czech account validation

[Register](../../../README.md) · [Czechia / banking](../../../tax.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Validate the domestic prefix and account separately before suggesting bank details.

## Legal basis

**Scope** December 2026 review

[Decree 169/2011 Sb. § 5 and annex](https://www.cnb.cz/export/sites/cnb/cs/legislativa/.galleries/vyhlasky/vyhlaska_169_2011.pdf#page=3), 2026.

[Details and validPart](../../../../../support/tax/countries/cz/spayd/accounts.go#L12) apply right-aligned weights 6,3,7,9,10,5,8,4,2,1 separately to each part. Prefix 19 gives 2 + 9 = 11. The main part cannot be all zeroes. A single nonzero digit cannot pass because each weight and digit is nonzero modulo 11. This check is separate from QR encoding.

## Current implementation

[validPart](../../../../../support/tax/countries/cz/spayd/accounts.go#L21)

## Formula and rounding

For prefix and account separately, weight digits by 6,3,7,9,10,5,8,4,2,1 aligned right. The sum must be divisible by 11. Reject all-zero accounts.

## Expected calculation and worked example

For 19-19/0800 both padded parts end in 19, giving 1 × 2 + 9 = 11 each. Both checks pass.

## Edge cases

Check an all-zero account even though the weighted sum is divisible by 11.

## Tests

[Scenario review](../../../combination-audit.md#currency-invoice-classification-and-payment-codes) · 24 December 2026

Related scenarios: [test](../../../../../support/tax/countries/cz/spayd/spayd_test.go#L23).
