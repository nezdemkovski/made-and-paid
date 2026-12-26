# DOC-43 · Electronic invoice preparation

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Verified

**Last verified** 24 December 2026

**Code reviewed** 26 December 2026

## Purpose

Preserve the difference between deposits and ordinary payments during export.

## Legal basis

**Scope** Exchange standards for Czech issuers, December 2026

[Peppol BIS BR-CO-16](https://docs.peppol.eu/poacc/billing/3.0/rules/ubl-tc434/BR-CO-16/) subtracts the paid amount and adds rounding to the inclusive amount. [ISDOC 6.0.2 A.6](https://isdoc.cz/6.0.2/doc/isdoc.html) deducts previously claimed amounts and untaxed deposits. With 1,000 inclusive, 200 deposited and 50 paid, the serialized amounts due were 750 in UBL and 800 in ISDOC, as expected. With 1,210.48 inclusive and −0.48 rounding the outputs were 960 and 1,010. For a taxed advance of 121 against 242 plus 50 paid, the respective results were 71 and 121. Czech accounting VAT under [§ 29(1)(l)](https://www.zakonyprolidi.cz/cs/2004-235#p29) now agrees in ISDOC and the [Peppol accounting-currency tax total](https://docs.peppol.eu/poacc/billing/3.0/syntax/ubl-invoice/cac-TaxTotal/cbc-TaxAmount/) for the tested gross and net cases. This verifies those arithmetic outputs only.

[Peppol BIS § 5.6.1](https://docs.peppol.eu/poacc/billing/3.0/bis/) uses document type 381 to reverse the invoice, retaining the original signs. [BR-27](https://docs.peppol.eu/poacc/billing/3.0/rules/ubl-tc434/BR-27/) requires a nonnegative net unit price. GOBL moves a discount sign to the quantity. For a credit of a positive sale, the exporter reverses the internal negative amount once before UBL serialization.

## Current implementation

[NormalizeCreditOwned](../../../../support/tax/peppol/peppol.go#L24), [accounting VAT](../../../../support/tax/peppol/peppol.go#L56), [accounting.go:13](../../../../support/tax/countries/cz/localcurrency/accounting.go#L13), [formats.go:11](../../../../support/documents/formats.go#L11). · [invoice_exports.go](../../../../actions/invoice_exports.go) · [faults.go](../../../../support/documents/faults.go)

## Formula and rounding

Prepare the GOBL invoice, distinguish deposits from ordinary payments and assign 100% to a supplied due date. For a Czech issuer with a direct foreign quote, calculate CZK VAT before UBL removes included taxes. Replace only the accounting-currency tax total. Use historical advance amounts plus the converted settlement for taxed claims.

## Expected calculation and worked example

At 25 CZK/EUR and 21%, EUR 1 gross gives CZK 4.34 tax in both files. EUR 0.02 net gives CZK 0.11 even though the document currency tax rounds to zero. Returning the EUR 1 gross sale produces a type 381 credit of EUR 1.00 with positive tax amounts of EUR 0.17 and CZK 4.34. For EUR 1.10 gross rounded to a whole unit, the credit carries −0.10 rounding and 1.00 payable.

## Edge cases

A [zero-gross correction](../../countries/de/einvoicing/DE-26-german-correction-direction.md) still uses type 381. Reverse its signed lines once before export. A zero balance can hide a nonzero change in the tax base and VAT.

Complete Peppol Schematron validation and recipient acceptance are outside this arithmetic check.

## Tests

[document_amounts_regression_test.go:18](../../../../tests/feature/document_amounts_regression_test.go#L18), [settlement_test.go:74](../../../../support/tax/countries/cz/localcurrency/settlement_test.go#L74), [formats_test.go:47](../../../../support/tax/formats_test.go#L47).

[Zero-gross credit through the shared exporter](../../../../support/documents/german_completeness_test.go) · [Credit sign and rounding](../../../../tests/feature/document_amounts_regression_test.go#L90) · [Discount quantity and accounting tax](../../../../support/tax/peppol/peppol_test.go#L14).
