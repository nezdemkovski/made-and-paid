# ACT-90 · Pipeline and stage limits

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Keep deal pipelines within the supported size.

## Legal basis

The application sets these limits for this workflow. No statutory threshold applies to this product choice.

## Current implementation

[deal_flows.go](../../../../actions/deal_flows.go#L44) · [deal_flows.go](../../../../actions/deal_flows.go#L54)

## Formula and rounding

Require a pipeline name and stage names up to 255 characters each. Require between one and 50 stages inclusive.

## Expected calculation and worked example

A pipeline containing 50 valid stages meets the count limit. Adding one fails it.

## Edge cases

A named pipeline with no stages fails validation.

## Tests

[deals_test.go](../../../../tests/feature/deals_test.go)

These tests exercise related workflows. Direct coverage of each boundary has not been established.
