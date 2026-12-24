# WEB-20 · Account-local event time

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Group events by the company’s calendar day.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[format.ts:121](../../../../resources/js/lib/format.ts#L121), [use-company-clock.ts:4](../../../../resources/js/features/navigation/lib/use-company-clock.ts#L4), [Show.tsx:94](../../../../resources/js/pages/MCPApprovals/Show.tsx#L94), [Events.tsx:67](../../../../resources/js/pages/User/Events.tsx#L67)

## Formula and rounding

Convert an instant to a day and 24-hour HH:mm using the account zone when supplied. Compare to the supplied today and yesterday before falling back to a date. Group event headings on day change. MCP approval expiry uses browser-local short date and time.

## Expected calculation and worked example

2026-01-01T23:30Z in Prague is 00:30 on 2 January and appears under today when today is 2 January.

## Edge cases

Check an event close to midnight during a daylight-saving transition.

## Tests

Related scenarios: [test](../../../../tests/e2e/tests/company-clock.spec.ts#L7).
