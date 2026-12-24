# REP-10 · Rounded report rows and totals

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Separate per-period rounding from aggregation of displayed rows.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Year](../../../../support/tax/reports/year.go#L46), [Sums.totals](../../../../support/tax/reports/reports.go#L32), [grouped totals](../../../../support/reportquery/ledger.go#L72)

## Formula and rounding

Round income, expenses and their unrounded difference separately per row. Totals use rounded row income and expenses. In the annual breakdown, only the total row resets prior sums to zero.

## Expected calculation and worked example

In a two-decimal currency, two monthly raw incomes of 10.005 each round to 10.01 and total 20.02.

## Edge cases

Check the yearly view where prior totals reset but individual comparisons remain.

## Tests

See [net sales, corrections and grouped totals](../../../../tests/feature/report_amounts_test.go#L134).

Direct coverage in [annual totals](../../../../support/tax/reports/year_test.go#L20).

Related suite examples: [year-on-year comparisons](../../../../tests/feature/reports_test.go#L212), [goals](../../../../tests/feature/reports_test.go#L351), [MCP](../../../../tests/feature/mcp_reports_test.go#L11).
