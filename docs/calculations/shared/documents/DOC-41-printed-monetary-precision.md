# DOC-41 · Printed monetary precision

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep unit detail while presenting currency totals consistently.

## Legal basis

**Scope** Czech transactions, December 2026

[VAT Act § 29(1)(f, i–l)](https://www.zakonyprolidi.cz/cs/2004-235#p29) requires extent of supply, net unit price and applicable tax details for an ordinary invoice. [Accounting Act § 11(1)(c)](https://www.zakonyprolidi.cz/cs/1991-563#p11) requires the amount or unit price and quantity. Displaying 0.1234 for ten units allows a reader to reconstruct 1.234 before rounding. Printing only 0.12 would suggest 1.20. The display scales and verbal fraction format are product choices.

## Current implementation

[FormatMoney](../../../../support/documents/format.go#L19), [AmountInWords](../../../../support/documents/words.go#L36)

## Formula and rounding

Printed amounts use currency precision. Unit prices retain additional places. Quantities use up to three places and rates up to six. Amounts in words first take currency precision, then split sign, whole and fractional parts.

## Expected calculation and worked example

Ten units at EUR 0.1234 produce EUR 1.23 after currency rounding while the printed unit price retains 0.1234.

## Edge cases

Check a three-place currency and a fractional quantity with trailing zeroes.

## Tests

Related scenarios: [test](../../../../support/documents/format_test.go#L104).
