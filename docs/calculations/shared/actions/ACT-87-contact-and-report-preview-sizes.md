# ACT-87 · Contact and report preview sizes

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Limit the number of entries shown in contact summaries and ranking previews.

## Legal basis

The application sets these limits for this workflow. No statutory threshold applies to this product choice.

## Current implementation

[contact_overviews.go](../../../../actions/contact_overviews.go#L14) · [reports.go](../../../../actions/reports.go#L20) · [report_rankings.go](../../../../actions/report_rankings.go)

## Formula and rounding

Show up to five recent active contacts, five overdue-for-invoicing suggestions and five entries per customer or supplier ranking. Report ranking previews also request five entries per ranking. Contact search returns at most 50 matches ordered by lowercased name and then ID.

## Expected calculation and worked example

Seven eligible suppliers and three customers yield five suppliers and three customers in the contact overview.

## Edge cases

The full uninvoiced list passes a null limit. The preview cap does not change eligibility.

## Tests

[contact_overview_test.go](../../../../tests/feature/contact_overview_test.go) · [reports_test.go](../../../../tests/feature/reports_test.go)

These tests exercise related workflows. Direct coverage of each boundary has not been established.
