# OPS-21 · Exchange feed timeout

[Register](../../../README.md) · [Operational limits](../../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Bound the wait for the daily exchange feed.

## Legal basis

This is an operational choice. It does not establish a statutory deadline.

## Current implementation

[cnb.go](../../../../../support/tax/countries/cz/cnb/cnb.go#L27)

## Formula and rounding

Set a three-second timeout on the HTTP request for the selected date.

## Expected calculation and worked example

The configured wait for a request at 14:30:01 ends at 14:30:04.

## Edge cases

The age of the exchange rate is assessed separately under [TAX-39](TAX-39-cnb-rate-per-currency-unit.md).

## Tests

[cnb_test.go](../../../../../support/tax/countries/cz/cnb/cnb_test.go) covers the related workflow. A test of this exact timeout was not established.
