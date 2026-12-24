# REP-25 · Account balance and freshness

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show each account in its native currency with the latest update time.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[BankBalancesOf](../../../../actions/dashboard.go#L411)

## Formula and rounding

Each visible account’s balance in its own currency = opening balance + all movements. Last update is the latest timestamp across the account and movements.

## Expected calculation and worked example

Opening EUR 1,000 plus 250 received and 90 spent leaves EUR 1,160. A movement updated Tuesday after a Monday account edit makes Tuesday the latest update.

## Edge cases

Check a new account with no movements.

## Tests

See [dashboard](../../../../tests/feature/dashboard_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
