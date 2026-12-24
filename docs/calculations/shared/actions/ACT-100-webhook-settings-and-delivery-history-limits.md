# ACT-100 · Webhook settings and delivery history limits

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Limit stored endpoint settings and the delivery history shown for a webhook.

## Legal basis

The application sets these limits for this workflow. No statutory threshold applies to this product choice.

## Current implementation

[webhooks.go](../../../../actions/webhooks.go#L31) · [webhooks.go](../../../../actions/webhooks.go#L69) · [webhooks.go](../../../../actions/webhooks.go#L174)

## Formula and rounding

Allow up to 2,000 characters for the URL and 1,000 for the authorization header. Select the latest 50 deliveries by descending ID.

## Expected calculation and worked example

For consecutive delivery IDs 1 through 52, the list starts at 52 and ends at 3.

## Edge cases

A URL within the length bound still needs to pass URL validation. The history limit does not delete records.

## Tests

[webhooks_test.go](../../../../tests/feature/webhooks_test.go)

These tests exercise related workflows. Direct coverage of each boundary has not been established.
