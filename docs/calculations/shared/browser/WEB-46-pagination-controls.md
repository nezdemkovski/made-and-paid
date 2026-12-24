# WEB-46 · Pagination controls

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Hide navigation when there is only one real page.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[pagination.tsx:52](../../../../resources/js/components/common/pagination.tsx#L52), [Show.tsx:386](../../../../resources/js/pages/Contacts/Show.tsx#L386), [Sessions.tsx:55](../../../../resources/js/pages/User/Sessions.tsx#L55)

## Formula and rounding

Strip first and last navigation links for the page count. Hide the pager at one or fewer pages. Contact history steps ±1 within first and last page. Session deletion preserves page numbers above one.

## Expected calculation and worked example

Five links including previous and next give three numbered pages.

## Edge cases

Check a single numbered link between the two controls.

## Tests

Related workflow: [invoice-list.spec.ts](../../../../tests/e2e/tests/invoice-list.spec.ts). Coverage of the exact example and boundary above has not been established.
