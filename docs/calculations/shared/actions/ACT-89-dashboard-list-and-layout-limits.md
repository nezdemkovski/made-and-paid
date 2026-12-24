# ACT-89 · Dashboard list and layout limits

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Bound recent invoice results and the size of each stored dashboard.

## Legal basis

The application sets these limits for this workflow. No statutory threshold applies to this product choice.

## Current implementation

[dashboard.go](../../../../actions/dashboard.go#L26) · [dashboard.go](../../../../actions/dashboard.go#L56) · [dashboard.go](../../../../actions/dashboard.go#L68)

## Formula and rounding

Order latest invoices by issue date descending and then ID descending. Return up to six. Accept at most 20 widgets and at most 20 links per quick-links widget.

## Expected calculation and worked example

Seven invoices on one issue date yield the six highest IDs.

## Edge cases

A widget of another type must have no links. Individual cell placement has separate bounds.

## Tests

[dashboard_test.go](../../../../tests/feature/dashboard_test.go) · [dashboard_queries_test.go](../../../../tests/feature/dashboard_queries_test.go)

These tests exercise related workflows. Direct coverage of each boundary has not been established.
