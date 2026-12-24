# SUP-04 · Document unit lookup

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Map familiar unit labels to standard unit identifiers without altering quantities.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[documents.go](../../../../support/tax/documents/documents.go#L126), [units.go](../../../../support/tax/countries/cz/units.go#L30)

## Formula and rounding

A nonempty unit list must match the line count. Fill only missing unit keys. The Czech lookup lowercases, trims whitespace and drops one trailing period. It maps labels to units without scaling quantities.

## Expected calculation and worked example

A Czech line with quantity 3 and unit HOD. maps to hours and retains quantity 3.

## Edge cases

Check that two lines and a single supplied unit name raise a count error.

## Tests

Related scenarios: [test](../../../../support/tax/documents/documents_test.go#L202).
