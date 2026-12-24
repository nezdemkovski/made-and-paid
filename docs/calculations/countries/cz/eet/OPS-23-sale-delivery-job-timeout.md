# OPS-23 · Sale delivery job timeout

[Register](../../../README.md) · [Operational limits](../../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Bound one queued sale submission.

## Legal basis

The queue budget is internal. [Act 180/2026 §§ 19–20](https://www.zakonyprolidi.cz/cs/2026-180#p19) addresses response time and subsequent delivery under the published 2027 regime. The job timeout alone cannot establish compliance with either obligation.

## Current implementation

[eet.go](../../../../../listeners/eet.go#L13), [eet.go](../../../../../listeners/eet.go#L24)

## Formula and rounding

Configure one queue try and a 60-second job timeout.

## Expected calculation and worked example

A job starting at 10:00 has a configured timeout at 10:01 with zero automatic retries from this policy.

## Edge cases

Separately dispatched resends can increase the attempt count under [TAX-52](TAX-52-eet-delivery-attempts.md).

## Tests

[eet_test.go](../../../../../tests/feature/eet_test.go#L251) covers the related workflow. A test of this exact timeout was not established.
