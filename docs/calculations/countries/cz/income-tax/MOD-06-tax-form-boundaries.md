# MOD-06 · Tax form boundaries

[Register](../../../README.md) · [Czechia / income tax](../../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Keep months and nonnegative deduction entries within input bounds.

## Legal basis

**Scope** 2025–27

[ITA § 15](https://www.zakonyprolidi.cz/cs/1992-586#p15) limits deductions by amount and eligibility. [§ 35c](https://www.zakonyprolidi.cz/cs/1992-586#p35c) uses qualifying child months. Twelve months fit a calendar year, but a 21st otherwise qualifying gift can still matter. The 20-row limit and nonnegative input checks are form policies. This model cannot establish entitlement or the amount actually paid.

See [TAX-10](TAX-10-personal-and-spouse-credits.md).

## Current implementation

[Settings and yearly forms](../../../../../actions/taxes.go#L40), [TaxAdvance](../../../../../models/tax.go#L245), [deductions](../../../../../models/tax.go#L186), [children](../../../../../models/tax.go#L240)

## Formula and rounding

Tax office, main activity, data box number and accounting software each allow up to 255 characters. The yearly forms allow up to 20 child records and 12 advances. The employment social base must be nonnegative with at most two decimal places. Tax advances accept months 1–12 and nonnegative social, health and income tax amounts. Child and student counts allow 0–12. A positive mortgage needs a duration of 1–12 or distinct payment months in 1–12. Multiple loans need exact calendars for partial years. Rate allocations accept one nonnegative CZK amount per supported rate. Monetary amounts support two decimal places. Accrual and FX adjustments allow either sign and an optional starting month. Nonzero FX adjustments require a single method. The voluntary social base accepts nonnegative whole crowns. Each deduction list independently accepts at most 20 entries with nonnegative amounts. These are form constraints, not statutory limits.

## Expected calculation and worked example

Mortgage duration 12 and a list of 20 gifts satisfy the size bounds.

## Edge cases

A 21st gift exceeds the list limit.

## Tests

[Validation and persistence](../../../../../tests/feature/income_estimate_test.go) · [taxes_test.go](../../../../../tests/feature/taxes_test.go). Coverage of the exact example and boundary above has not been established.
