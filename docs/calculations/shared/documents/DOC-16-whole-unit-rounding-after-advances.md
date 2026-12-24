# DOC-16 · Whole-unit rounding after advances

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Round the outstanding amount once after deducting advances.

## Legal basis

**Scope** Czech transactions, December 2026

For a Czech payment rounded to whole crowns, [VAT Act § 36(5)](https://www.zakonyprolidi.cz/cs/2004-235#p36) excludes the payment adjustment from the base and [§ 37(b)](https://www.zakonyprolidi.cz/cs/2004-235#p37) removes it before gross tax calculation. The adjustment of −0.18 in the example changes the settlement to CZK 605 and leaves the taxable amounts intact. Verification covers that separation only. Choosing to round, applying it after advances and resolving ties are implementation choices.

## Current implementation

[PrepareOwned](../../../../support/tax/documents/documents.go#L54), [applyRounding](../../../../support/tax/documents/documents.go#L74)

## Formula and rounding

With RoundTotal start from Due after advances or Payable when Due is absent. Subtract the previous adjustment. Rebuild with adjustment = R₀(balance) − balance. Ties round away from zero. For 1,210.48 with a 605.30 advance, adjustment is −0.18 and amount due is 605.00.

R rounds to the result currency’s precision. R₀ rounds to a whole unit.

## Expected calculation and worked example

1,210.48 less 605.30 leaves 605.18. A −0.18 adjustment makes 605.00 due.

## Edge cases

Check that −100.50 rounds to −101.00 and recalculating keeps the same adjustment.

## Tests

[Scenario review](../../document-audit.md) · 24 December 2026

See [refusal before rounding](../../../../support/tax/documents/documents_test.go#L230).

Related scenarios: [test](../../../../support/tax/documents/documents_test.go#L94).
