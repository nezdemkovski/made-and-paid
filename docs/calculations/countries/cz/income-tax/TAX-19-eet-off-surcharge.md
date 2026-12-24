# TAX-19 · EET OFF surcharge

[Register](../../../README.md) · [Czechia / income tax](../../../tax.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 24 December 2026

## Purpose

Add the optional surcharge to eligible first-band monthly tax.

## Legal basis

**Scope** 2027, amount for an eligible registered payer

[ITA § 38lk(7–8)](https://www.zakonyprolidi.cz/cs/1992-586/zneni-20270101#p38lk) and [Financial Administration EET OFF guidance](https://financnisprava.gov.cz/cs/financni-sprava/media-a-verejnost/tiskove-zpravy-gfr/tiskove-zpravy-2026/pausalni-dan-2027-nove-zalohy-a-moznost-eet-off) add 1,400 to first-band income tax.

[Surcharge](../../../../../support/tax/countries/cz/incometax/flattax.go#L13) gives 1,500 tax and 11,061 total. The switch does not establish registration or prior business income of at most 1,000,000.

See [annual inputs, statute abbreviations and sources](../../../cz-income.md#period-and-source-conventions).

## Current implementation

[Annual options](../../../../../support/tax/countries/cz/incometax/schedule.go) · [Form data](../../../../../support/tax/countries/cz/records.go) · [Advance form](../../../../../resources/js/features/countries/cz/income-tax/components/advances-form.tsx)

[flatTaxRows](../../../../../support/tax/countries/cz/incometax/flattax.go#L13), [2027 surcharge](../../../../../support/tax/countries/cz/incometax/rules_2027.go#L15)

The server lists the bands with a surcharge in the selected year. The flat-tax form offers the EET switch for a listed band, using the first band when the setting is empty.

## Formula and rounding

EETOff adds 1,400 per month to first-band income tax only in 2027.

## Expected calculation and worked example

For the first band in 2027, enabling EET OFF increases tax from 100 to 1,500 and the total monthly amount from 9,661 to 11,061.

## Edge cases

Check the same switch in the second band and in 2026.

## Tests

[Scenario review](../../../income-tax-audit.md) · 24 December 2026

Related scenarios: [test](../../../../../support/tax/countries/cz/incometax/flattax_test.go#L9).
