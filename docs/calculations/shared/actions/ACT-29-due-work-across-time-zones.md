# ACT-29 · Due work across time zones

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Find due jobs without issuing tomorrow's local documents early.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[runDueGenerators](../../../../actions/recurring.go#L45), [invoice loop](../../../../actions/generators.go#L421), [expense loop](../../../../actions/expense_generators.go#L332)

## Formula and rounding

The due sweep preselects next dates through tomorrow in UTC, then processes due occurrences through company-local today and schedule end. An explicit run date replaces both cutoffs. Sum returned work counts across accounts and pages, retaining partial counts on error.

**Dates and rates for ACT-29.** [Recurring invoices](../../../../actions/generators.go#L450) use occurrence day for the taxable date unless configured to use the previous month’s last day. [Recurring expenses](../../../../actions/expense_generators.go#L351) use occurrence day for both receipt and tax. An occurrence on the [company-local creation day](../../../../actions/recurring.go#L23) keeps the saved rate. Other occurrences [look up the taxable date](../../../../actions/generators.go#L439) under [DOC-08](../documents/DOC-08-exchange-rate-lookup.md). If there is no quote, the helper falls back to the saved rate only when daily rates are unsupported. Provider errors propagate.

## Expected calculation and worked example

When UTC is June 1 and a company is already on June 2, its June 2 occurrence can run.

## Edge cases

A schedule end before the occurrence still excludes it.

## Tests

See [issue recurring invoices job](../../../../tests/feature/issue_recurring_invoices_job_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
