# REP-24 · Unpaid and overdue cards

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Distinguish customer receivables, refunds and open expenses.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[UnpaidOverviewOf](../../../../actions/dashboard.go#L328), [owedSums](../../../../support/tax/reports/unpaid.go#L28)

## Formula and rounding

Cards count and sum balances. Split open and sent documents including pro formas into positive receivables and absolute negative refunds. Skip zeros. Open expenses are separate. Overdue requires a due date strictly before today.

## Expected calculation and worked example

An overdue receivable of 500, a refund balance of −80 due today and a zero balance give one overdue receivable of 500 and one refund of 80.

## Edge cases

Check a document due today, which is not yet overdue.

## Tests

Direct coverage in [outstanding amounts](../../../../support/tax/reports/unpaid_test.go#L5).

See [dashboard](../../../../tests/feature/dashboard_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
