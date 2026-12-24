# MOD-04 · VAT rate representation

[Register](../../README.md) · [Shared / models](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Preserve percentage points without redundant zeros.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Default](../../../../database/migrations/schema_accounts.go#L123), [plain](../../../../models/vat_rate.go#L17)

## Formula and rounding

The default VAT rate column uses numeric(9,6). For JSON and percentage conversion, trim trailing fractional zeros and the trailing decimal point. 12.500000 becomes 12.5 percentage points.

## Expected calculation and worked example

A stored 12.500000 serializes as 12.5.

## Edge cases

A whole percentage loses its decimal point.

## Tests

Related scenarios: [settings test](../../../../tests/feature/settings_test.go#L202).
