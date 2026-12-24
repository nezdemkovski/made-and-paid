# DOC-07 · Effective VAT rates

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Verified

**Last verified** 24 December 2026

**Code reviewed** 24 December 2026

## Purpose

Offer rates that GOBL has enabled on the selected date.

## Legal basis

**Scope** Czech transactions, December 2026

For Czech standard and reduced rates on 1 December 2026, the list contains 21% and 12%, matching [VAT Act § 47(1–2)](https://www.zakonyprolidi.cz/cs/2004-235#p47) and the [Financial Administration rate guidance](https://financnisprava.gov.cz/assets/cs/prilohy/d-seznam-dani/Informace_GFR_ke_zmenam_sazeb_DPH_od_1_1_2024.pdf). The caller must supply the relevant tax date, including the receipt date for a taxable advance. This check covers the available percentages only. Classification of goods and services under the annexes is separate. The [2015 introduction of the second reduced rate](https://financnisprava.gov.cz/cs/dane/dane/dan-z-pridane-hodnoty/informace-stanoviska-a-sdeleni/vykazovani-druhe-snizene-sazby-dph-ve-formulari-priznani-k-dph-s-ucinnosti-od-1-1-2015) and the 2024 reform define the historical 10% window.

## Current implementation

[regimes.go:30](../../../../support/tax/regimes/regimes.go#L30).

## Formula and rounding

Select active GOBL VAT rates on the requested date. Add the Czech second reduced rate of 10% from 1 January 2015 through 31 December 2023 because the installed regime omits it.

## Expected calculation and worked example

On 31 December 2023 the Czech list contains 21%, 15% and 10%. On 1 January 2024 it contains 21% and 12%.

## Edge cases

Check both edges of the historical window and keep the classification of an individual supply separate.

## Tests

[regimes_test.go:12](../../../../support/tax/regimes/regimes_test.go#L12), [regimes_test.go:63](../../../../support/tax/regimes/regimes_test.go#L63).
