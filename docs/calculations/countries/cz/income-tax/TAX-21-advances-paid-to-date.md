# TAX-21 · Advances paid to date

[Register](../../../README.md) · [Czechia / income tax](../../../tax.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Sum the recorded payments for each levy through the selected month.

## Legal basis

**Scope** 2025–27

[ITA § 38a(1)](https://www.zakonyprolidi.cz/cs/1992-586#p38a) governs crediting ordinary advances. The monthly input grid is an application convention.

[advancesByMonth](../../../../../support/tax/countries/cz/incometax/advances.go#L25) takes the last entry for a month. Two submitted entries of 100 then 200 yield 200. No bank reconciliation or late-payment date check occurs here.

See [annual inputs, statute abbreviations and sources](../../../cz-income.md#period-and-source-conventions).

## Current implementation

[advancesByMonth](../../../../../support/tax/countries/cz/incometax/advances.go#L25)

## Formula and rounding

Missing months have zero payments. The last duplicate wins. Paid = sum of advances by levy through the current month.

## Expected calculation and worked example

With social payments of 500 in January, none in February and 700 in March, February shows 500 paid and March shows 1,200.

## Edge cases

Check duplicate entries for one month because the last one wins.

## Tests

Direct coverage in [replacement and future advances](../../../../../support/tax/countries/cz/incometax/advances_test.go#L9).

Related scenarios: [test](../../../../../support/tax/countries/cz/incometax/incometax_test.go#L71).
