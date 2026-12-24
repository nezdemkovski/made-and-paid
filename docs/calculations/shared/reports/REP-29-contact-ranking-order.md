# REP-29 · Contact ranking order

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Aggregate entries by contact and order positive totals within a year.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Ranking.Add](../../../../support/tax/reports/ranking_totals.go#L26), [MCPRankingsOf](../../../../actions/mcp_reports.go#L161)

## Formula and rounding

Use issue year. Group by nonzero contact ID, otherwise name. Count entries and sum amounts. Keep only positive rounded totals, descending up to the limit. MCP caps results at one page.

## Expected calculation and worked example

Contact 4 has 500 and −100 while contact 9 has 450. The ranking lists 9 at 450 before 4 at 400 across two entries for 4.

## Edge cases

Check an absent contact ID and two contacts sharing a name.

## Tests

Direct coverage in [positive balances](../../../../support/tax/reports/ranking_totals_test.go#L16).

See [reports](../../../../tests/feature/reports_test.go#L324) for the related workflow. Coverage of the exact example and boundary above has not been established.
