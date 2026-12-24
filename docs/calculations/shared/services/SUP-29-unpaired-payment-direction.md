# SUP-29 · Unpaired payment direction

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Classify unmatched bank movements in the digest and feed.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[notifications.go](../../../../support/notifications/notifications.go#L15), [labels.go](../../../../support/feeds/labels.go#L85)

## Formula and rounding

The notification digest calls an unpaired payment incoming only for a present positive movement. The feed calls it outgoing only for a present negative movement. For zero or missing movements the digest therefore says outgoing and the feed says incoming.

## Expected calculation and worked example

A movement of −25 is outgoing in both views. A zero movement is outgoing in the digest and incoming in the feed.

## Edge cases

Check missing movement data for the same disagreement.

## Tests

Related scenarios: [test](../../../../support/notifications/notifications_test.go#L23).
