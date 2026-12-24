# ACT-48 · Inbox capacity

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show outstanding inbox work separately from upload capacity.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[inboxFiles](../../../../actions/inbox.go#L58), [InboxOverviewOf](../../../../actions/inbox.go#L82), [reserveInboxSpace](../../../../actions/inbox.go#L156), [detachment](../../../../actions/files.go#L304)

## Formula and rounding

Inbox badge = files with inbox status and no linked expense + undeleted expense drafts. Hide the badge without expense access. Remaining slots = max(0, 250 − files only). Reserve space for incoming files including detached inbox attachments. Reject a resulting count above 250. Per-file limit shown is 4,096 × 1,024 bytes.

## Expected calculation and worked example

With 248 inbox files and four drafts the badge reads 252 but two upload slots remain.

## Edge cases

A detached attachment returning to the inbox also needs a slot.

## Tests

See [inbox limits](../../../../tests/feature/inbox_limits_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
