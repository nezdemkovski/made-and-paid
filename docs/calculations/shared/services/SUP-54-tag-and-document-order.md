# SUP-54 · Tag and document order

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

List untagged activity first and rank other groups by activity.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[tag_shares.go](../../../../support/tax/reports/tag_shares.go#L67), [tag_year.go](../../../../support/tax/reports/tag_year.go#L91)

## Formula and rounding

Tag groups put untagged first, then descending rounded income + rounded expenses. The document list sorts newest first with higher IDs first on matching dates.

## Expected calculation and worked example

After the untagged group, income 80 plus expenses 50 ranks ahead of income 120 plus zero expenses.

## Edge cases

Check that equal document dates put the higher ID first.

## Tests

Related scenarios: [test](../../../../support/tax/reports/boundaries_test.go#L61).
