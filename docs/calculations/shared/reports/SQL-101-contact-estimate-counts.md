# SQL-101 · Contact estimate counts and preview limits

[Register](../../README.md) · [Reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 at `8e85d69`

## Purpose

Show how many estimates belong to a contact while loading only the rows needed for the current view.

## Legal basis

The preview size and the scope of the contact detail panel are product choices.

## Current implementation

[ContactEstimateSectionOf](../../../../actions/contact_details.go#L267) counts matching rows before applying the [view limits](../../../../actions/contact_details.go#L16). The [contact handler](../../../../handlers/contacts/detail.go#L60) exposes the preview and expanded list to members with invoice access.

## Formula and rounding

Count estimates with the contact's company ID and contact ID and a null deletion timestamp. Return up to five items in the preview and up to 500 in the expanded panel. Sort by issue date descending, then ID descending. The count is an integer over the full selection in both views.

## Expected calculation and worked example

With seven estimates, one deleted, the count is six. The preview contains five rows and the expanded panel contains six. If two rows share the last visible date, the higher ID comes first.

## Edge cases

The overview year does not restrict this count. The query has no draft or status filter. With no matches the result has count zero and an empty list. The [estimate tab totals](REP-38-estimate-and-expense-tabs.md) use different filters.

## Tests

[Contact details](../../../../tests/feature/contact_details_test.go#L49) checks the count and expanded panel. [Section visibility](../../../../tests/feature/contact_details_test.go#L84) covers restricted access. These examples do not exercise the 500-row boundary.
