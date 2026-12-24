# WEB-64 · Connected companies

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show the companies already shared under each grant.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[ConnectedApps.tsx:235](../../../../resources/js/pages/User/ConnectedApps.tsx#L235), [ConnectedApps.tsx:314](../../../../resources/js/pages/User/ConnectedApps.tsx#L314), [member-form.tsx:55](../../../../resources/js/features/members/components/member-form.tsx#L55)

## Formula and rounding

Group connected companies by grant, show one-based group indices and company counts, and exclude shared companies from addition. Member section choices stay in grantable order.

## Expected calculation and worked example

Two companies on grant A and one on grant B form two groups with counts 2 and 1.

## Edge cases

Check that an already shared company cannot be added twice.

## Tests

Related workflow: [connected-apps.spec.ts](../../../../tests/e2e/tests/connected-apps.spec.ts). Coverage of the exact example and boundary above has not been established.
