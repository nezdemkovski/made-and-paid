# DE-53 · Domestic input VAT review

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** 27 December 2026 for the statutory boundary of ordinary domestic input VAT

**Code reviewed** 27 December 2026

## Purpose

Keep an uncertain supplier charge out of automatic German input VAT deductions across reports.

## Legal basis

[UStG § 15(1) no. 1](https://www.gesetze-im-internet.de/ustg_1980/__15.html) requires legally owed VAT on a business purchase and normally a qualifying invoice. The supplier country alone establishes neither condition. The country check is a conservative product decision. An overseas supplier may legitimately charge German tax. Verify the invoice and place of supply before claiming it.

## Current implementation

[Shared eligibility check](../../../../../support/tax/countries/de/accounting/input_vat.go) · [UStVA](../../../../../support/tax/countries/de/vatreport/purchases.go) · [DATEV](../../../../../actions/german_accounting.go) · [EÜR](../../../../../actions/german_accounting_eur.go)

## Formula and rounding

For an ordinary purchase with nonzero input VAT, the saved supplier country must be DE to proceed automatically. Use the supplier snapshot on the expense. Changing a contact later leaves the assessment unchanged. UStVA sends a foreign or missing country to review and omits the deduction. EÜR and DATEV stop before returning an attachment. For DATEV and EÜR, also check each saved VAT band. A nonzero tax amount or a nonzero gross amount at a nonzero rate requires supplier review outside DE. The check uses the stored amounts without further rounding. Other eligibility checks still apply.

## Expected calculation and worked example

A payer records EUR 100 plus EUR 19 charged by an Austrian supplier. The worksheet flags the purchase. Neither field 185 nor DATEV BU 0009 can be exported automatically. For an eligible domestic purchase paid in full, the same amounts produce EUR 19 in field 185 and a gross EUR 119 posting with BU 0009.

## Edge cases

Credits follow the same rule. A EUR 0.02 expense at 19% still carries a DATEV input key even when VAT rounds to zero. Opposite VAT amounts of EUR 133 and −133 still produce separate postings. A purchase entirely at 0% needs no input key. Non-payers have no input deduction and retain gross costs. Self-assessment follows [DE-34](../vat/DE-34-input-vat-and-eu-purchases.md). Reverse charge remains outside the supported expense exports.

## Tests

[Missing country and signed tax](../../../../../support/tax/countries/de/accounting/exports_test.go) · [Domestic and foreign expense downloads](../../../../../tests/feature/german_input_vat_test.go) · [Purchase review and deduction timing](../../../../../support/tax/countries/de/vatreport/report_test.go)
