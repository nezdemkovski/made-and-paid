# REP-32 · Supplier and creditor rankings

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Rank suppliers and outstanding creditors by qualifying pre-tax expenses.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Issuer capability](../../../../actions/report_rankings.go#L17) · [Ranking.Expenses](../../../../support/reportquery/rankings.go#L38)

## Formula and rounding

Suppliers use subtotal_local of live expenses, filtering to tax-deductible entries only for issuers with income-tax support, optionally restricted to paid expenses. Creditors use the same measure for open expenses, optionally overdue only. Each contributes the full pre-tax amount.

## Expected calculation and worked example

An open deductible bill with subtotal 500, gross 605 and 105 still payable contributes the full 500 to the creditor ranking.

## Edge cases

Check paid-only supplier and overdue-only creditor views separately.

## Tests

[Supplier rankings include 17.25 for DE and US and exclude the same flagged expense for CZ](../../../../tests/feature/reports_test.go#L600).

See [paid suppliers, overdue creditors and account isolation](../../../../tests/feature/report_queries_test.go#L12).

See [reports](../../../../tests/feature/reports_test.go#L324) for the related workflow. Coverage of the exact example and boundary above has not been established.
