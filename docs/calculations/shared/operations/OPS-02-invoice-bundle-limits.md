# OPS-02 · Invoice bundle limits

[Register](../../README.md) · [Shared / operations](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Cap the size of a bulk invoice request.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Bundle](../../../../handlers/invoicebundles/invoicebundles.go#L23), [maximum](../../../../actions/bulk.go#L17), [routes](../../../../routes/web.go#L18)

## Formula and rounding

The invoice bundle form requires 1–500 IDs. Document routes configured with documentLimits allow 5,000 fields. The shared upload limit is 26 MiB.

## Expected calculation and worked example

A bundle with 500 IDs meets the count limit.

## Edge cases

An empty bundle fails the minimum.

## Tests

Related workflow: [bulk_test.go](../../../../tests/feature/bulk_test.go). Coverage of the exact example and boundary above has not been established.
