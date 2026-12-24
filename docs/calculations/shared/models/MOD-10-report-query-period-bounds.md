# MOD-10 · Report query period bounds

[Register](../../README.md) · [Shared / models](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Check the requested year and period before selecting report data.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Bounds](../../../../models/account.go#L105), [report period](../../../../handlers/reportperiods/reportperiods.go#L19), [tax query](../../../../handlers/taxes/taxes.go#L25), [VAT query](../../../../handlers/vatstatements/vatstatements.go#L21), [tagreports](../../../../handlers/tagreports/tagreports.go#L23), [goals](../../../../handlers/goals/goals.go#L33), [vatthresholds](../../../../handlers/vatthresholds/vatthresholds.go#L21), [detail](../../../../handlers/contacts/detail.go#L26), [rankings](../../../../handlers/rankings/rankings.go#L29)

## Formula and rounding

The report period query accepts nonzero years from 1990 through 2100 and nonzero period numbers from 1 through 12. Zero leaves the corresponding bound check inactive. The income tax schedule still needs an exact supported year.

## Expected calculation and worked example

Year 2026 and period 12 satisfy both bounds.

## Edge cases

Year 2101 fails even with a valid period.

## Tests

Related workflow: [reports_test.go](../../../../tests/feature/reports_test.go). Coverage of the exact example and boundary above has not been established.
