# DOC-54 · VAT selection in expense ISDOC exports

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Verified

**Last verified** 24 December 2026

**Code reviewed** 24 December 2026

## Purpose

Rebuild the supplier’s expense lines and payment amounts for an ISDOC file.

## Legal basis

**Scope** Exchange standards for Czech issuers, December 2026

[Czech VAT Act § 29(1)(i–l)](https://www.zakonyprolidi.cz/cs/2004-235#p29) describes the supplier’s invoice figures, including tax where required. [ISDOC 6.0.2 A.6](https://isdoc.cz/6.0.2/doc/isdoc.html) links the invoiced amounts, deposits and payable. For 1,000 invoiced and an ordinary payment of 400, the export test retains 1,000 payable with zero deposits. A non-payer buyer can still receive a taxable invoice. Both net and gross HTTP downloads now preserve the supplier tax regardless of the buyer’s deduction rights.

## Current implementation

[expense_documents.go:43](../../../../actions/expense_documents.go#L43).

## Formula and rounding

Include VAT when liability is transferred, the stored supplier is a VAT payer or a saved line has a nonzero VAT rate. Use the reverse-charge key where applicable. Ordinary payments do not become ISDOC deposits.

## Expected calculation and worked example

A supplier charging CZK 100 net at 21% exports CZK 21 tax and 121 payable. The same amounts result from CZK 121 inclusive.

## Edge cases

A stored zero percentage alone cannot distinguish an exempt supply from one outside VAT.

## Tests

[document_amounts_regression_test.go:8](../../../../tests/feature/document_amounts_regression_test.go#L8), [invoice_exports_test.go:156](../../../../tests/feature/invoice_exports_test.go#L156).
