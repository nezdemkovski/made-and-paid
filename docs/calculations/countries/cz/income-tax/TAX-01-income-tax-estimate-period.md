# TAX-01 · Income tax estimate period

[Register](../../../README.md) · [Czechia / income tax](../../../tax.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 after the dashboard availability change · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Separate results to date from the full tax year.

## Legal basis

**Scope** 2025–27

[ITA § 16b](https://www.zakonyprolidi.cz/cs/1992-586#p16b) defines the calendar tax year. The dashboard snapshot and access to earlier verified schedules are product choices.

[TaxEstimateOf](../../../../../actions/taxes.go#L314) counts June as six months even on 1 June. Annual amounts include later entries. Other years are rejected.

See [annual inputs, statute abbreviations and sources](../../../cz-income.md#period-and-source-conventions).

## Current implementation

[Panel visibility](../../../../../actions/dashboard_panels.go) follows issuer capability. [Dashboard data](../../../../../actions/dashboard.go) separates an unavailable year from an estimate. [Widget](../../../../../resources/js/features/income-tax/components/tax-overview-widget.tsx) and [year selector](../../../../../resources/js/pages/Taxes/Index.tsx) keep verified years accessible.

[TaxEstimateOf](../../../../../actions/taxes.go#L314), [year selection](../../../../../support/tax/countries/cz/incometax/constants.go#L64)

## Formula and rounding

Reject unsupported years. The current estimate includes entries through today and counts the current month. Count 12 months for past years and zero for future years. Annual calculations use the full calendar year.

## Expected calculation and worked example

On 15 June 2026, entries of 400 on 1 June and 600 on 30 June give 400 to date over six months and 1,000 for the year.

## Edge cases

In 2028 the Czech panel remains visible with links to the verified years 2025–27. No 2028 estimate is generated. A company without an income tax module has no panel.

## Tests

[Unsupported year](../../../../../tests/feature/taxes_test.go) · [Panel](../../../../../tests/feature/dashboard_test.go) · [Schedule selection](../../../../../tests/e2e/tests/taxes.spec.ts)
