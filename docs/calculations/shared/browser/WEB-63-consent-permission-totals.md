# WEB-63 · Consent permission totals

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Explain the balance of read and write permissions.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[MCPConsent.tsx:41](../../../../resources/js/pages/Auth/MCPConsent.tsx#L41), [MCPConsent.tsx:106](../../../../resources/js/pages/Auth/MCPConsent.tsx#L106), [connection-permissions.tsx:17](../../../../resources/js/components/common/connection-permissions.tsx#L17), [assistant-permissions.ts:28](../../../../resources/js/lib/assistant-permissions.ts#L28)

## Formula and rounding

Preselect the sole company. Remove offline scope from displayed permission counts. Changes = write scopes, reads = remaining permissions. Group selection preserves unrelated permissions. Summarize approval categories from selected write scopes.

## Expected calculation and worked example

Two read scopes, one write scope and offline access display three permissions, including one change and two reads.

## Edge cases

Deselect a group while retaining unrelated permissions.

## Tests

Related workflow: [mcp-oauth.spec.ts](../../../../tests/e2e/tests/mcp-oauth.spec.ts). Coverage of the exact example and boundary above has not been established.
