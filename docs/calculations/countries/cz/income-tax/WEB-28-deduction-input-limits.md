# WEB-28 · Deduction input limits

[Register](../../../README.md) · [Czechia / income tax](../../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Keep deductions positive and spouse months within the year.

## Legal basis

**Scope** 2025–27

[ITA § 35ba(3)](https://www.zakonyprolidi.cz/cs/1992-586#p35ba) counts qualifying months and [§ 15](https://www.zakonyprolidi.cz/cs/1992-586#p15) concerns qualifying amounts actually provided or paid. The combined twelve-month guard reflects the calendar year. Dropping blank and zero entries, numbering controls and clearing an empty selection are interface choices. A positive entry may still be ineligible.

See [TAX-10](TAX-10-personal-and-spouse-credits.md).

## Current implementation

[deductions-form.tsx:41](../../../../../resources/js/features/countries/cz/income-tax/components/deductions-form.tsx#L41), [deductions-form.tsx:185](../../../../../resources/js/features/countries/cz/income-tax/components/deductions-form.tsx#L185), [deductions-form.tsx:374](../../../../../resources/js/features/countries/cz/income-tax/components/deductions-form.tsx#L374), [Settings.tsx:118](../../../../../resources/js/pages/Taxes/Settings.tsx#L118)

## Formula and rounding

Skip blank and zero entries using string checks. Rely on form and server validation for negative figures. Accept explicit mortgage payment months, CZK allocations by rate, a whole-crown social insurance base and a starting month for corrections. A nonzero exchange-rate correction requires a single annual method. Offer 0–12 months, disabling totals above 12 across spouse categories. Number accessible mortgage and child labels from one. Empty flat-rate selection becomes null.

## Expected calculation and worked example

With 9 ordinary spouse months, 3 disability months are allowed and 4 are disabled.

## Edge cases

Try a zero mortgage amount and a blank flat-rate selection.

## Tests

Related scenarios: [test](../../../../../tests/e2e/tests/taxes.spec.ts#L110).
