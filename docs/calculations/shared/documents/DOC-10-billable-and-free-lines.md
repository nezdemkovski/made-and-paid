# DOC-10 · Billable and free lines

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Preserve meaningful items while removing blank rows.

## Legal basis

**Scope** Czech transactions, December 2026

[VAT Act § 29(1)(f, i–l)](https://www.zakonyprolidi.cz/cs/2004-235#p29) requires the extent and subject of supply and applicable pricing and tax details on an ordinary tax invoice. [Accounting Act § 11(1)](https://www.zakonyprolidi.cz/cs/1991-563#p11) also requires transaction details. Keeping an unnamed CZK 50 line preserves the arithmetic, but its [placeholder name](../../../../support/documents/gobl.go#L202) cannot establish what was supplied. Filtering empty rows is an editor choice. A zero price alone does not determine VAT treatment.

## Current implementation

[CleanLines](../../../../support/documents/documents.go#L71), [Calculate](../../../../support/documents/calculate.go#L54)

## Formula and rounding

Skip lines only when both name is empty and price is zero. Clear rates when VAT is disabled. Empty input returns zero totals and empty breakdowns.

## Expected calculation and worked example

A named free item and an unnamed 50.00 item survive. An unnamed zero-price item is removed.

## Edge cases

Check that empty input returns no VAT or line rows.

## Tests

See [line and payment conversion failures](../../../../support/documents/gobl_inputs_test.go#L67).

Related scenarios: [test](../../../../support/documents/bridge_test.go#L106).
