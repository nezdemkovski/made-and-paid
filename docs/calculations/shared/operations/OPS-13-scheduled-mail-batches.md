# OPS-13 · Scheduled mail batches

[Register](../../README.md) · [Shared / operations](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Bound scans and distinguish retries from unique job windows.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Email jobs](../../../../jobs/emails.go#L20), [listeners](../../../../listeners/emails.go#L26)

## Formula and rounding

Scan due email in ID batches of 100. Both scan and individual message jobs set four-minute timeouts and 15-minute uniqueness. The message key is its ID. Email listeners separately specify three tries with one- and five-minute backoffs.

## Expected calculation and worked example

201 due messages require batches of 100, 100 and 1.

## Edge cases

An empty scan dispatches no delivery jobs.

## Tests

Related workflow: [pending_sweeps_test.go](../../../../tests/feature/pending_sweeps_test.go#L37). Coverage of the exact example and boundary above has not been established.
