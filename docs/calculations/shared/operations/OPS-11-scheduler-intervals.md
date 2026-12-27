# OPS-11 · Scheduler intervals

[Register](../../README.md) · [Shared / operations](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Set the frequency of recurring work checks.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Schedule](../../../../commands/schedule.go#L13), [runDay](../../../../commands/run_day.go#L14)

## Formula and rounding

Record scheduler and worker progress every minute. Check scheduled mail, storage recovery and expired MCP access every five minutes. Run recurring documents, tasks, EET, reminders, digests and monthly summary selection hourly. Recover interrupted workflow runs every five minutes. Once a day, delete personal access tokens that expired more than 24 hours ago and workflow runs that finished more than 24 hours ago. The command date overrides the per-company day when supplied.

## Expected calculation and worked example

In an uninterrupted hour a five-minute schedule has twelve slots.

## Edge cases

An explicit processing date overrides the local default.

## Tests

Related workflow: [pending_sweeps_test.go](../../../../tests/feature/pending_sweeps_test.go). Coverage of the exact example and boundary above has not been established.
