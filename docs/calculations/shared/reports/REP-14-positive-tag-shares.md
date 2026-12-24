# REP-14 · Positive tag shares

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Show each positive group's share of income or expense independently.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[tagShare](../../../../support/tax/reports/tag_shares.go#L22) · [tagSums](../../../../support/tax/reports/tag_shares.go#L31)

## Formula and rounding

Calculate income and expense shares separately as 100 × positive rounded group amount / sum of positive rounded groups, with a single rounding to one decimal in `decimal.ProportionAt`. A nonpositive amount or denominator yields zero.

## Expected calculation and worked example

Income groups of 200, 100 and −50 produce shares of 66.7%, 33.3% and 0% using 300 as denominator.

## Edge cases

124,500,000,000,000.00 out of 1,000,000,000,000,000.01 is just below 12.45% and yields 12.4%. Rounding the ratio before converting to tenths would give 12.5%.

## Tests

Direct coverage in [positive shares and rounding](../../../../support/tax/reports/tag_shares_test.go#L17).

Related suite examples: [year-on-year comparisons](../../../../tests/feature/reports_test.go#L212), [goals](../../../../tests/feature/reports_test.go#L351), [MCP](../../../../tests/feature/mcp_reports_test.go#L11).
