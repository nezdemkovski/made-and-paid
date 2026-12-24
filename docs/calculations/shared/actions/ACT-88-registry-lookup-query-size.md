# ACT-88 · Registry lookup query size

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Avoid sending empty or oversized queries to the company registry.

## Legal basis

The application sets these limits for this workflow. No statutory threshold applies to this product choice.

## Current implementation

[contacts.go](../../../../actions/contacts.go#L48) · [contacts.go](../../../../actions/contacts.go#L85)

## Formula and rounding

Call the registry only when the query contains 1–100 bytes. Go measures the byte length of the supplied string.

## Expected calculation and worked example

Fifty copies of č occupy 100 UTF-8 bytes. Appending one ASCII letter exceeds the limit.

## Edge cases

An empty or oversized query returns an empty suggestion list before registry lookup. Browser lookup timing is separate.

## Tests

[contacts_test.go](../../../../tests/feature/contacts_test.go)

These tests exercise related workflows. Direct coverage of each boundary has not been established.
