# OPS-24 · Branding image size limit

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Keep the logo and signature upload limits consistent with the document image reader.

## Legal basis

The file size limit is a product choice.

## Current implementation

[Logo](../../../../handlers/appearancelogo/appearancelogo.go), [Signature](../../../../handlers/appearancesignature/appearancesignature.go), [Storage read limit](../../../../actions/files.go)

## Formula and rounding

Each image may contain at most 512 × 1,024 = 524,288 bytes. The cap applies to each uploaded file before embedding.

## Expected calculation and worked example

A 524,288-byte PNG passes the size check. Adding one byte fails and leaves the previous image attached.

## Edge cases

Image validation also applies. Multipart headers and base64 expansion are outside this calculation.

## Tests

[Both upload boundaries and replacement](../../../../tests/feature/files_test.go)
