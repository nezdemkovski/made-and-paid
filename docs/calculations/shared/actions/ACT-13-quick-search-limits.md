# ACT-13 · Quick search limits

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Bound results independently for each accessible entity type.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[search](../../../../actions/search.go#L114)

## Formula and rounding

Quick search trims surrounding whitespace, requires at least two Unicode code points and returns up to five results per permitted entity type.

## Expected calculation and worked example

Eight contacts and three invoices matching a two-letter term yield five contacts and three invoices.

## Edge cases

A single multibyte letter is one code point.

## Tests

See [search](../../../../tests/feature/search_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
