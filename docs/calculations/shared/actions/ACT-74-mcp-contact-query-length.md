# ACT-74 · MCP contact query length

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `8e85d69`

## Purpose

Reject empty and oversized search terms before matching contacts.

## Legal basis

This is an application limit.

## Current implementation

[mcp_contacts.go](../../../../actions/mcp_contacts.go)

## Formula and rounding

Trim outer whitespace, then require 1 to 255 Unicode code points and no NUL. The search pattern is built after this check.

## Expected calculation and worked example

Two spaces followed by 255 letters trim to exactly 255 letters. A further letter fails.

## Edge cases

Whitespace alone fails. The query also excludes archived contacts and scopes matches to the selected company.

## Tests

[mcp_test.go](../../../../tests/feature/mcp_test.go)

The contact search and invalid filter scenarios exercise this workflow. The upper endpoint is not established by them.
