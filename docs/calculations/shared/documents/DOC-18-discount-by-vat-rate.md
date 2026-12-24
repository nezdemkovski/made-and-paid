# DOC-18 · Discount by VAT rate

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Apply one percentage discount across differently taxed items.

## Legal basis

**Scope** Czech transactions, December 2026

[VAT Act § 36(5)](https://www.zakonyprolidi.cz/cs/2004-235#p36) reduces the taxable base for a discount granted at supply. [§ 29(1)(i)](https://www.zakonyprolidi.cz/cs/2004-235#p29) requires a discount to be shown separately when outside the unit price. [§ 37](https://www.zakonyprolidi.cz/cs/2004-235#p37) provides the net and gross VAT methods. The example below leaves 90 and 45 net, hence 18.90 and 5.40 VAT. The negative lines retain the respective rates. A later change of consideration falls under [§ 42](https://www.zakonyprolidi.cz/cs/2004-235#p42) and requires a separate correction assessment.

For gross prices of 121 and 112, a 10% discount creates −12.10 and −11.20. Reapplying gross pricing leaves 108.90 and 100.80, giving 180 net, 29.70 VAT and 209.70 payable. At 12.5%, rounding the 15.125 discount to 15.13 and the other to 14.00 leaves 203.87. The timing of this rounding is a product convention.

## Current implementation

[DiscountLines](../../../../support/documents/discount.go#L32), [DiscountOwned](../../../../support/tax/documents/allocations.go#L87)

## Formula and rounding

Apply a discount in (0, 100] percent to entered prices in tax-exclusive mode. For each rate base create a quantity-one line priced at −R(Percent.Of(base)). Without rates use the whole sum. Omit zeroes and sort by descending rate.

R rounds to the result currency’s precision. R₀ rounds to a whole unit.

## Expected calculation and worked example

A 10% discount on 100 at 21% and 50 at 12% creates lines of −10 and −5 at their original rates.

## Edge cases

Check that 100% is accepted and 0% is rejected.

## Tests

[Scenario review](../../document-audit.md) · 24 December 2026

See [failure before discount allocation](../../../../support/tax/documents/allocations_test.go#L252).

See [invalid discount inputs](../../../../support/documents/discount_test.go#L83).

Ran the [discount tests](../../../../support/documents/discount_test.go#L22) and recalculated mixed gross prices after 10%, 12.5% and 100% discounts. The 100% case returned zero base, VAT and payable.
