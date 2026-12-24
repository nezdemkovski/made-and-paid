# ACT-78 · Document email override limits

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `8e85d69`

## Purpose

Bound optional message overrides before applying them to the draft.

## Legal basis

This is an application limit.

## Current implementation

[document_messages.go](../../../../actions/document_messages.go) · [emails.go](../../../../actions/emails.go)

## Formula and rounding

Validate To and Cc separately at 1,000 characters each. Subject and body have independent caps of 255 and 20,000 characters, respectively. Supplied subject and body must be filled.

## Expected calculation and worked example

A subject of 255 characters with a 10-character body fits the length rules. Adding one subject character fails regardless of the unused body allowance.

## Edge cases

Omitting an override keeps the draft value. Address parsing and recipient-count limits still apply.

## Tests

[api_invoices_test.go](../../../../tests/feature/api_invoices_test.go) · [emails_test.go](../../../../tests/feature/emails_test.go)

The template and recipient scenarios cover the delivery workflow. They do not directly assert these four field caps.
