# OPS-17 · Dashboard goal year

[Register](../../README.md) · [Operational limits](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Open the plan for the next local calendar year.

## Legal basis

The planning year is a navigation choice independent of the fiscal reporting period.

## Current implementation

[dashboardprops.go](../../../../handlers/dashboardprops/dashboardprops.go#L65), [chart-panel.tsx](../../../../resources/js/features/dashboard/components/chart-panel.tsx#L151)

## Formula and rounding

Add one to the year of models.Today(ctx). The dashboard uses this integer as the goals query parameter.

## Expected calculation and worked example

On 3 December 2026 the link targets 2027.

## Edge cases

At 23:30 UTC on 31 December 2026 the test clock already reads 1 January locally. The target becomes 2028.

## Tests

[dashboard_test.go](../../../../tests/feature/dashboard_test.go#L72) checks the configured values.
