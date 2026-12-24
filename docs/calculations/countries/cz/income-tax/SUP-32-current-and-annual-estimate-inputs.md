# SUP-32 · Current and annual estimate inputs

[Register](../../../README.md) · [Czechia / income tax](../../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Keep period-to-date figures independent from the annual projection.

## Legal basis

**Scope** 2025–27

[ITA § 16b](https://www.zakonyprolidi.cz/cs/1992-586#p16b) defines the calendar year as the tax period. A partial-year snapshot and its fallback to annual data are display choices. A January snapshot can include December receipts when the caller omits its current list. An empty list prevents that fallback.

See [TAX-01](TAX-01-income-tax-estimate-period.md).

## Current implementation

[incometax.go](../../../../../support/tax/countries/cz/incometax/incometax.go#L68)

## Formula and rounding

Clamp elapsed months to 0–12. A nil current income or expense list independently reuses the annual list. A present empty list sums to zero. The annual projection includes declared corrections in full. Current figures use them from the selected month. Outside flat tax, current insurance uses elapsed activity and the side-activity flag checks all 12 months. Flat tax returns before that flag is assigned and reports zero expenses.

## Expected calculation and worked example

For annual income 12,000, a nil current income list uses 12,000 while an explicit empty list uses zero.

## Edge cases

Check that a request for 13 months is capped at 12.

## Tests

Related scenarios: [test](../../../../../support/tax/countries/cz/incometax/earnings_test.go#L33).
