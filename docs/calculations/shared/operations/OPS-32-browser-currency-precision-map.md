# OPS-32 · Browser currency precision map

[Register](../../README.md) · [Request and storage limits](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Use the server currency definitions for the number of fractional places shown in the browser.

## Legal basis

This is an application rule.

## Current implementation

[root_view.go](../../../../bootstrap/root_view.go) · [money.go](../../../../support/money/money.go) · [app.html](../../../../resources/views/app.html) · [format.ts](../../../../resources/js/lib/format.ts)

## Formula and rounding

Look up each supported currency in the GOBL currency registry. Use two places when the definition is missing. Send only entries whose precision differs from two. The browser uses the mapped value if present and otherwise uses two.

## Expected calculation and worked example

JPY maps to zero and KWD to three. CZK, EUR and USD need no map entries and display with two places.

## Edge cases

A stored zero is a valid precision. The lookup must distinguish it from a missing key. This mapping does not perform currency conversion or monetary rounding. See [UI-01](../display/UI-01-money-precision.md) for formatting.

## Tests

[international_documents_test.go](../../../../tests/feature/international_documents_test.go) · [payment_currency_test.go](../../../../tests/feature/payment_currency_test.go)

These workflows check server amounts in different currencies. They do not check the serialized map directly.
