# ACT-86 · CSV import file size

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Bound contact and inventory uploads before reading the records.

## Legal basis

The application sets these limits for this workflow. No statutory threshold applies to this product choice.

## Current implementation

[contact_exchange.go](../../../../actions/contact_exchange.go#L31) · [contact_exchange.go](../../../../actions/contact_exchange.go#L69) · [inventory_exchange.go](../../../../actions/inventory_exchange.go)

## Formula and rounding

The shared import form sets the file maximum to 5 × 1,024 KiB, or 5,242,880 bytes.

## Expected calculation and worked example

A 4 MiB CSV fits the size limit. A 6 MiB CSV exceeds it.

## Edge cases

The file is required. Only csv and txt extensions pass the extension check. Row validation follows file validation.

## Tests

[contact_csv_test.go](../../../../tests/feature/contact_csv_test.go) · [inventory_test.go](../../../../tests/feature/inventory_test.go)

These tests exercise related workflows. Direct coverage of each boundary has not been established.
