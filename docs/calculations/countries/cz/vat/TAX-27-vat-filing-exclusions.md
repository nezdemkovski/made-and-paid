# TAX-27 · VAT filing exclusions

[Register](../../../README.md) · [Czechia / vat](../../../tax.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Separate documents that cannot enter the filing from those carrying warnings.

## Legal basis

**Scope** 2026

[Czech VAT Act 235/2004 Sb.](https://www.zakonyprolidi.cz/cs/2004-235) · [Omitted](../../../../../support/tax/countries/cz/vat/issues.go#L21) excludes a whole document for an unknown rate in a checked band or a domestic purchase missing the supplier’s DIČ. [§ 73(5)](https://www.zakonyprolidi.cz/cs/2004-235#p73) allows other evidence for incomplete documents. An excluded purchase needs review before concluding there is no deduction.

## Current implementation

[Omitted](../../../../../support/tax/countries/cz/vat/issues.go#L21)

## Formula and rounding

Omit the entire document for a domestic purchase without a supplier VAT ID or an unknown applicable rate. Check rates on non-RC sales, RC purchases and domestic purchases.

## Expected calculation and worked example

Of three otherwise valid domestic purchases, one missing its supplier VAT ID leaves two included and one omitted.

## Edge cases

Check an unknown applicable rate on just one row of a mixed-rate document.

## Tests

Related scenarios: [test](../../../../../support/tax/countries/cz/vat/issues_test.go#L56).
