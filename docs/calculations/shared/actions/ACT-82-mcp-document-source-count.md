# ACT-82 · MCP document source count

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `8e85d69`

## Purpose

Prevent competing sources from determining the lines and totals of a draft.

## Legal basis

This is an application limit.

## Current implementation

[mcp_document_write.go](../../../../actions/mcp_document_write.go) · [mcp_document_write_templates.go](../../../../actions/mcp_document_write_templates.go)

## Formula and rounding

Ignore zero identifiers. Reject a negative identifier or more than one positive source, including repeated values. For invoices check the existing invoice, invoice copy, generator, estimate, correction target and proforma source. For estimates and templates compare the existing ID with the copy source.

## Expected calculation and worked example

One estimate ID with every other invoice source zero passes the source count. A second positive generator ID fails even if the two IDs have the same value.

## Edge cases

An empty set of sources is allowed. A proforma request also conflicts with an existing invoice ID, a correction, a proforma source or tax-document IDs. A tax-document list cannot accompany a correction or a proforma source. Later checks still apply.

## Tests

[mcp_documents_write_test.go](../../../../tests/feature/mcp_documents_write_test.go) · [mcp_writes_test.go](../../../../tests/feature/mcp_writes_test.go)

The draft, copy and advance tests cover workflows. They do not enumerate all pairs of conflicting sources.
