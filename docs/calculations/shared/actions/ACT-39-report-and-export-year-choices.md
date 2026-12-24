# ACT-39 · Report and export year choices

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Build valid navigation ranges for each screen.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[ReportYearsOf](../../../../actions/reports.go#L256), [export years](../../../../actions/exports.go#L126), [inventory](../../../../actions/inventory_moves.go#L441)

## Formula and rounding

Report years run from 2009 through next year. Export years descend from this year to 2010. Inventory years start at 2010 and end at the later of today’s year and the selected year. Inventory month ends one day before the next month starts.

## Expected calculation and worked example

In 2026 reports extend to 2027, exports start at 2026 and inventory selected for 2028 extends to 2028.

## Edge cases

February 2024 ends on the 29th.

## Tests

See [reports](../../../../tests/feature/reports_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
