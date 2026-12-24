# DOC-01 · Currency precision limits

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Keep stored totals representable without silent rounding.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[FitsCurrency](../../../../support/money/money.go#L57), [scaledTotals](../../../../support/documents/totals.go#L16)

## Formula and rounding

Trim fractional trailing zeroes and normalize negative zero. Allow 12 whole digits excluding the sign and the GOBL currency scale, default two. Check document and local totals separately before rescaling.

## Expected calculation and worked example

EUR 12.3400 fits and stores as 12.34. EUR 12.341 fails the precision check.

## Edge cases

Check that a 13-digit whole amount fails even with no fraction.

## Tests

See [signed zero and small refunds](../../../../support/money/money_test.go#L84).

Direct coverage in [local currency precision](../../../../support/documents/totals_test.go#L19).

Related scenarios: [test](../../../../support/money/money_test.go#L12).
