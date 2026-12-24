# WEB-43 · Balance and draft summaries

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Summarize overdue documents and available drafts.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[unpaid-panel.tsx:45](../../../../resources/js/features/dashboard/components/unpaid-panel.tsx#L45), [drafts-page.tsx:16](../../../../resources/js/features/drafts/components/drafts-page.tsx#L16), [drafts-widget.tsx:159](../../../../resources/js/features/dashboard/components/drafts-widget.tsx#L159)

## Formula and rounding

For incoming balances distinguish none unpaid, none overdue, all overdue or some overdue by comparing counts. A draft list is empty only when both manual and autosaved collections are empty. Small panels show the first draft only.

## Expected calculation and worked example

With five unpaid invoices and two overdue, the panel shows some overdue.

## Edge cases

Check zero unpaid and an autosaved-only draft list.

## Tests

Related workflow: [dashboard.spec.ts](../../../../tests/e2e/tests/dashboard.spec.ts). Coverage of the exact example and boundary above has not been established.
