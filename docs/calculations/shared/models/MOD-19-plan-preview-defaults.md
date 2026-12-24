# MOD-19 · Plan preview defaults

[Register](../../README.md) · [Shared / models](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Supply independent income and expense targets when no adjustments are entered.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Defaults](../../../../handlers/goals/goals.go#L18), [preview](../../../../handlers/goals/goals.go#L44)

## Formula and rounding

For an optional plan preview, a missing basis means issued. Missing income and expense adjustments default to +5% and −5% respectively. An explicit zero remains zero. A missing year uses the company's current year. See [REP-16](../reports/REP-16-suggested-monthly-plan.md) and [SUP-56](../services/SUP-56-missing-versus-zero-plan-adjustment.md).

## Expected calculation and worked example

Previous amounts of 100 each yield suggested income 105 and expenses 95.

## Edge cases

An explicit zero adjustment leaves 100 unchanged.

## Tests

Related scenarios: [test](../../../../tests/feature/reports_test.go#L351).
