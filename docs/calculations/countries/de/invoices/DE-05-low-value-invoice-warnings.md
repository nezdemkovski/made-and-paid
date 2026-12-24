# DE-05 · Low value invoice warnings

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Distinguish the German simplified invoice exception from the application’s export requirements.

## Legal basis

[UStDV § 33](https://www.gesetze-im-internet.de/ustdv_1980/__33.html) permits reduced invoice particulars for totals up to and including €250. The supplier identification number is outside that minimum set. The exception excludes supplies under UStG §§ 3c, 6a and 13b. [UStDV § 34a](https://www.gesetze-im-internet.de/ustdv_1980/__34a.html) preserves this exception for small businesses.

## Current implementation

[accounts.go](../../../../../actions/accounts.go) · [invoice_exports.go](../../../../../actions/invoice_exports.go) · [faults.go](../../../../../support/documents/faults.go) · [de.go](../../../../../support/tax/countries/de/de.go)

## Formula and rounding

The 2026 product warning and structured conversion checks are independent of gross value. They do not classify a sale under § 33 or round a total for comparison with the statutory ceiling.

## Expected calculation and worked example

An otherwise eligible €100 domestic consulting invoice can use simplified particulars. If both supported identifiers are missing, the application still warns and refuses structured conversion. At exactly €250 the statutory exception remains possible. At €250.01 it no longer applies.

## Edge cases

The tests check the €100 product result and gross amounts €249.99, €250.00 and €250.01 for a VAT payer and a § 19 seller. In each boundary case both formats export with a supported identifier. Removing only that identifier permits ordinary issue with the account warning and blocks structured export. A refusal says nothing about whether an ordinary invoice contains all required particulars.

## Tests

[German completeness scenarios](../../../../../support/documents/german_completeness_test.go) · [einvoices_test.go](../../../../../tests/feature/einvoices_test.go) · [germany_test.go](../../../../../support/documents/germany_test.go)
