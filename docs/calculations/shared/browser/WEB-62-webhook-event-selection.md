# WEB-62 · Webhook event selection

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Summarize selected events and active endpoints.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[event-matrix.tsx:25](../../../../resources/js/features/integrations/components/event-matrix.tsx#L25), [webhook-form.tsx:118](../../../../resources/js/features/integrations/components/webhook-form.tsx#L118), [webhook-workspace.tsx:68](../../../../resources/js/features/integrations/components/webhook-workspace.tsx#L68), [Index.tsx:20](../../../../resources/js/pages/Webhooks/Index.tsx#L20)

## Formula and rounding

Count subscribed events within each group. All selected means count equals group size, intermediate means above zero but below all. Rebuild selections in catalog order. Count repeated endpoint labels to disambiguate them. Inactive hooks = total − active.

## Expected calculation and worked example

Selecting two of three events gives an intermediate group state. Four endpoints with three active leave one inactive.

## Edge cases

Check two endpoints with the same label.

## Tests

Related scenarios: [test](../../../../tests/e2e/tests/integrations.spec.ts#L152).
