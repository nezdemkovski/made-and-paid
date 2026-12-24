# ACT-49 · Attachment size limits

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Bound the file count and byte volume of attachments and downloads.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[attachment checks](../../../../actions/files.go#L365), [mcpFile](../../../../actions/mcp_files.go#L51)

## Formula and rounding

Attachment uploads allow up to five files and a combined size at most 25 × 1,024² bytes including the incoming file. MCP downloads report raw byte length before Base64 encoding and reject more than 2 × 1,024² bytes.

## Expected calculation and worked example

Four attachments totaling 24 MiB can accept one 1 MiB file.

## Edge cases

A sixth file fails even if the combined size is small.

## Tests

See [mcp files](../../../../tests/feature/mcp_files_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
