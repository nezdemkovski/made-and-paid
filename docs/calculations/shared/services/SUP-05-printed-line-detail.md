# SUP-05 · Printed line detail

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show the relevant quantity and price information for the supplier.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[page.go](../../../../support/documents/page.go#L288)

## Formula and rounding

Print detailed lines for VAT payers or if any quantity differs from one or has a named unit. Payers see calculated net unit prices. Others see entered prices. Missing line summaries supply zero values.

## Expected calculation and worked example

A VAT payer entering 121 gross at 21% sees the net unit price of 100 on a detailed line.

## Edge cases

Check that a nonpayer with quantity one and a named unit still gets detailed rows.

## Tests

Related scenarios: [test](../../../../support/documents/page_test.go#L168).
