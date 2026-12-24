# MOD-11 · Quote status date

[Register](../../README.md) · [Shared / models](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show the date associated with the current quote status.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[DisplayStatus and StatusDate](../../../../models/estimate.go#L149)

## Formula and rounding

A quote expires only after its expiry date and only while open. Draft and explicit non-open statuses take priority. Display the expiry date for expired quotes or the local event date for sent, ordered, rejected and invoiced quotes. Missing timestamps fall back to issue date.

## Expected calculation and worked example

An open quote expiring May 5 displays expired on May 6 with status date May 5.

## Edge cases

A draft remains a draft after expiry.

## Tests

Related scenarios: [quote tests](../../../../tests/feature/estimates_test.go).
