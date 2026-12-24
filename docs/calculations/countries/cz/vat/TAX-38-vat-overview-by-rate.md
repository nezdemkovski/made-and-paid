# TAX-38 · VAT overview by rate

[Register](../../../README.md) · [Czechia / vat](../../../tax.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show original document amounts separately from the deductible share.

## Legal basis

**Scope** 2026

[Czech VAT Act 235/2004 Sb.](https://www.zakonyprolidi.cz/cs/2004-235) · [VATFilingOverview](../../../../../support/tax/countries/cz/overview.go#L45) shows bases and tax before proportional deduction in an internal spreadsheet. For VAT 210 and 50% entitlement the overview can show 210 while the deduction is 105. The [§ 47](https://www.zakonyprolidi.cz/cs/2004-235#p47) rates do not mandate this column layout.

## Current implementation

[VATFilingOverview](../../../../../support/tax/countries/cz/overview.go#L45)

## Formula and rounding

The document overview totals base and tax per rate before the deductible share and shows a separate zero-rate base. Add other observed positive rates to the 21, 12 and 10 columns.

## Expected calculation and worked example

Two 21% purchase rows of 100 and 200 show base 300 and VAT 63 in the overview even if only half is deductible.

## Edge cases

Check a zero-rate row alongside a historical reduced rate.

## Tests

Related scenarios: [test](../../../../../support/tax/countries/cz/vat/vat_test.go#L82).

The [return worksheet](../../../../../support/tax/countries/cz/overview.go#L123) now includes line 47 for qualifying marked passenger cars. The document worksheet retains full invoice amounts.
