# SUP-17 · GPC movement identity and account

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Preserve bank references and reconstruct the counterparty account.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[gpc.go](../../../../support/statements/gpc.go#L22), [gpc.go](../../../../support/statements/gpc.go#L77)

## Formula and rounding

Only 075 records with at least 97 characters after right trimming enter the movement parser. Codes 1 and 5 indicate a negative amount. Skip zero amounts of either sign before generating an identity. Identity is gpc:document:date:signed-minor-units:reference, with a dash for a missing document and leading zeroes removed from the reference and minor units. For the counterparty account strip leading zeroes, split any prefix before the final ten digits, strip account padding and append a nonzero four-digit bank code if available.

## Expected calculation and worked example

The 16 digits 0000192000145399 and bank code 0800 yield 19-2000145399/0800.

## Edge cases

Check that a movement record shorter than 97 characters is ignored.

## Tests

[Account reconstruction](../../../../support/statements/boundaries_test.go#L53) · [Zero and one heller](../../../../support/statements/boundaries_test.go#L87) · [Import and badges](../../../../tests/feature/todos_test.go#L217)
