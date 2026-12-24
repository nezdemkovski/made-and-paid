# ACT-25 · Spouse deduction months

[Register](../../../README.md) · [Czechia / income tax](../../../actions.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep combined ordinary and disability months within one year.

## Legal basis

**Scope** 2025–27

[ITA §§ 35ba(3) and 35bb](https://www.zakonyprolidi.cz/cs/1992-586#p35ba) count one twelfth for each month meeting the conditions on its first day. ZTP/P doubles that month’s amount. Nine ordinary and three doubled months give 9 × 2,070 + 3 × 4,140 = 31,050 CZK. The form correctly rejects a thirteenth month. This verifies the count limit only. Dates, shared household, care of a child under three and spouse income of at most 68,000 CZK require separate evidence.

See [TAX-10](TAX-10-personal-and-spouse-credits.md).

## Current implementation

[TaxDeductionsForm.Rules](../../../../../actions/taxes.go#L75)

## Formula and rounding

The deduction form limits ordinary spouse months to 0–12 and disability months to 0 through 12 minus ordinary months clamped to 0–12. For nine ordinary months at most three disability months remain. This is the form guard before [TAX-10](TAX-10-personal-and-spouse-credits.md).

## Expected calculation and worked example

Nine ordinary months leave three disability months. Four would exceed twelve.

## Edge cases

Twelve ordinary months leave zero disability months.

## Tests

[Scenario review](../../../income-tax-audit.md) · 24 December 2026

See [taxes](../../../../../tests/feature/taxes_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
