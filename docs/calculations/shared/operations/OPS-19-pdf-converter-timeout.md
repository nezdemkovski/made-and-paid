# OPS-19 · PDF converter timeout

[Register](../../README.md) · [Operational limits](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Bound an individual request to the PDF service.

## Legal basis

This is an operational choice. It does not establish a statutory deadline.

## Current implementation

[gotenberg.go](../../../../support/gotenberg/gotenberg.go#L37)

## Formula and rounding

The configured HTTP client timeout is 30 seconds per request.

## Expected calculation and worked example

A request beginning at 12:00:00 has a client timeout at 12:00:30.

## Edge cases

A shorter caller deadline may cancel conversion earlier.

## Tests

[invoice_pdfs_test.go](../../../../tests/feature/invoice_pdfs_test.go) covers the related workflow. A test of this exact timeout was not established.
