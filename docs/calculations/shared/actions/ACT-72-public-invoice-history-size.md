# ACT-72 · Public invoice history size

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Determine which other invoices a customer sees on a public invoice.

## Legal basis

The history size is a product choice. This review covers selection and count only.

## Current implementation

[invoiceHistory](../../../../actions/public_invoices.go#L116) and [siblingsShown](../../../../actions/public_invoices.go#L17).

## Formula and rounding

Use the contact override when available, otherwise the company setting. With no contact or history disabled, return zero rows. Count issued, non-cancelled invoices for the same company and contact, excluding the current invoice. For N eligible rows, portal mode shows N and `last_5` shows min(N, 5). Sort by issue date descending, then ID descending. Counts are integers.

## Expected calculation and worked example

Viewing the seventh of seven eligible invoices leaves six others. Portal mode returns six and the limited list shows invoices six through two.

## Edge cases

The current invoice can be older than other eligible invoices. A cancelled invoice and another contact’s invoice use none of the five slots.

## Tests

[History selection and contact overrides](../../../../tests/feature/public_invoices_test.go#L108) covers both counts and order with distinct issue dates. Equal-date ordering follows the query.
