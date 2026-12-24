# OPS-18 · Remote storage timeouts

[Register](../../README.md) · [Operational limits](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Bound remote document storage requests.

## Legal basis

This is an operational choice. It does not establish a statutory deadline.

## Current implementation

[app.go](../../../../bootstrap/app.go#L54)

## Formula and rounding

For the S3 disk type, configure a five-second connection limit and a one-minute request timeout.

## Expected calculation and worked example

The request timeout is 60 seconds. The two values do not imply a 65-second allowance.

## Edge cases

A differently typed disk skips both assignments.

## Tests

[storage_config_test.go](../../../../tests/feature/storage_config_test.go#L13) checks the configured values.
