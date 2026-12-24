# ACT-55 · Autosaved draft expiry

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Remove stale invoice and quote autosaves.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[expiry](../../../../actions/drafts.go#L87), [purge](../../../../actions/drafts.go#L118), [boundary](../../../../actions/drafts.go#L175)

## Formula and rounding

Autosaved invoice and estimate drafts show expiry seven days after saving. Purge only when updated strictly more than 168 hours ago. Report removed invoices plus estimates.

## Expected calculation and worked example

A draft updated 169 hours ago qualifies for removal.

## Edge cases

At exactly 168 hours it remains.

## Tests

See [drafts](../../../../tests/feature/drafts_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
