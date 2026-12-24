# DOC-13 · Tax-exclusive line totals

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Show the gross amount for an entered net price.

## Legal basis

**Scope** Czech transactions, December 2026

For a Czech taxable sale with a known net base and rate, [VAT Act § 36(1)](https://www.zakonyprolidi.cz/cs/2004-235#p36) excludes VAT from the base and [§ 37(a)](https://www.zakonyprolidi.cz/cs/2004-235#p37) gives tax as base times rate. CZK 100 × 21% gives 21 VAT and 121 gross. At 12% the same base gives 112 gross. This comparison covers the single-line arithmetic before any document adjustment. Summation of rounded lines is a separate check.

## Current implementation

[lineTotal](../../../../support/tax/documents/lines.go#L50)

## Formula and rounding

For tax-exclusive prices GOBL calculates line sum from quantity and price. Display R(line sum + line sum × r), or R(line sum) without a percentage.

R rounds to the result currency’s precision. R₀ rounds to a whole unit.

## Expected calculation and worked example

Two units at 50.00 net and 21% VAT produce 100.00 base and 121.00 gross.

## Edge cases

Check a line with no percentage and a fractional quantity.

## Tests

[Scenario review](../../document-audit.md) · 24 December 2026

Related scenarios: [test](../../../../support/tax/documents/documents_test.go#L58).
