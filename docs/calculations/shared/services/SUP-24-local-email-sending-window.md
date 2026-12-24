# SUP-24 · Local email sending window

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Delay email until the next permitted local time.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[window.go](../../../../support/emails/window.go#L15)

## Formula and rounding

Convert local hours and minutes to 60 × hour + minute. Disabled windows and times in [start, end) send immediately. Before start use today’s start, otherwise use the next calendar day’s start. Invalid clock strings convert to zero.

## Expected calculation and worked example

For a 09:00–17:00 window a message at 08:45 waits until 09:00, while one at 17:00 waits until 09:00 tomorrow.

## Edge cases

Check the next opening across a daylight-saving transition.

## Tests

Related scenarios: [test](../../../../support/emails/emails_test.go#L84).
