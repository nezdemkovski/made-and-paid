# UI-212 · Dashboard bucket navigation

[Register](../../README.md) · [Browser and templates](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Preserve the selected reporting period when opening a report from its chart.

## Legal basis

This is a display rule.

## Current implementation

[Bucket lookup](../../../../resources/js/features/dashboard/components/chart-panel.tsx#L95) · [Report link](../../../../resources/js/features/dashboard/components/chart-panel.tsx#L137) · [Previous and next](../../../../resources/js/features/dashboard/components/chart-panel.tsx#L196)

## Formula and rounding

Look up the selected key in the server’s [ordered periods](../reports/REP-65-dashboard-period-keys.md). Use the last index if the key is missing. Previous and next move by one within bounds. The report link takes the first four characters of the selected key as the year and retains the period granularity and reporting basis.

## Expected calculation and worked example

With the last two monthly keys 2025-12 and 2026-01, moving back once changes the linked year from 2026 to 2025.

## Edge cases

A successful period switch clears the selection. With no buckets, both navigation buttons are disabled and the report link omits the year. The separate goal link uses [OPS-17](../operations/OPS-17-dashboard-goal-year.md).

## Tests

[Dashboard scenarios](../../../../tests/e2e/tests/dashboard.spec.ts#L83) cover the six buckets and period loading. The cross-year previous button needs a separate assertion.
