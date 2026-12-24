# OPS-01 · List page sizes

[Register](../../README.md) · [Shared / operations](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Limit visible records per request.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Web event page size](../../../../actions/events.go#L18), [company events](../../../../handlers/events/events.go#L26), [contact events](../../../../handlers/contacts/detail.go#L56), [Invoices](../../../../handlers/invoices/invoices.go#L24), [expenses](../../../../handlers/expenses/expenses.go#L24), [quotes](../../../../handlers/estimates/estimates.go#L22), [contacts](../../../../handlers/contacts/contacts.go#L22), [API contacts](../../../../handlers/api/contacts/contacts.go#L12), [inventory](../../../../handlers/inventoryitems/inventoryitems.go#L16), [tasks](../../../../handlers/todos/todos.go#L14), [trash](../../../../handlers/trashedinvoices/trashedinvoices.go#L13), [EET](../../../../handlers/eetsales/eetsales.go#L12), [trashedexpenses](../../../../handlers/trashedexpenses/trashedexpenses.go#L13), [trashedestimates](../../../../handlers/trashedestimates/trashedestimates.go#L13), [api/inboxfiles](../../../../handlers/api/inboxfiles/inboxfiles.go#L17), [api/invoices](../../../../handlers/api/invoices/invoices.go#L13), [api/inventorymoves](../../../../handlers/api/inventorymoves/inventorymoves.go#L12), [api/estimates](../../../../handlers/api/estimates/estimates.go#L13), [api/expenses](../../../../handlers/api/expenses/expenses.go#L13), [api/expensegenerators](../../../../handlers/api/expensegenerators/expensegenerators.go#L12), [api/generators](../../../../handlers/api/generators/generators.go#L13), [api/todos](../../../../handlers/api/todos/todos.go#L10), [api/events](../../../../handlers/api/events/events.go#L10), [api/webhooks](../../../../handlers/api/webhooks/webhooks.go#L13), [api/inventoryitems](../../../../handlers/api/inventoryitems/inventoryitems.go#L13)

## Formula and rounding

Invoice, expense and quote pages use 40 entries. Web contacts use 50 versus 40 through the API. Inventory items and moves, tasks, trash, EET sales, inbox files, recurring invoice and expense schedules, API events and webhooks use 40 on the linked routes. The company event log and contact event history in the web app use 15 rows per page.

## Expected calculation and worked example

With 45 contacts, the web list fits one page and the API needs two.

## Edge cases

Exactly 40 API events fit one page. The same events occupy three web pages with 15, 15 and 10 rows.

## Tests

[Event log pagination](../../../../tests/feature/events_test.go) checks the 15-row web page. Related workflow: [api_pagination_test.go](../../../../tests/feature/api_pagination_test.go#L11). Coverage of the exact example and boundary above has not been established.
