# ACT-11 · Pipeline utilization

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show pipeline occupancy and choose the next suggested number.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[deal counts](../../../../actions/deal_flows.go#L94), [DealFlowPrefillOf](../../../../actions/deal_flows.go#L121)

## Formula and rounding

Pipeline settings count deals of all statuses per pipeline, including zero for an empty pipeline. A stage is in use if any deal references it. Suggest the current pipeline count plus one for a new pipeline.

## Expected calculation and worked example

With three pipelines the next suggestion is 4. A pipeline with one won and one lost deal counts 2.

## Edge cases

An empty pipeline must still appear.

## Tests

See [deals](../../../../tests/feature/deals_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
