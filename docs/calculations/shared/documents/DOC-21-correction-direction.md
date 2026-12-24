# DOC-21 · Correction direction

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` and the working tree

## Purpose

Choose whether a correction credits or debits the customer.

## Legal basis

**Scope** Czech VAT, December 2026 review including historical examples where stated

[VAT Act, 2026 wording](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101), §§ 42 and 45(1)(h–j), require the correction to express the changes in base, tax and total. Under [ISDOC 6.0.2](https://isdoc.cz/6.0.2/doc/isdoc.html) A.6 a positive type 2 amount is a credit. A change of +100 and −10 net at 21% increases the amount due by 108.90. The exporter now selects type 3 for this mixed adjustment. The law governs the amounts. Type selection implements the exchange format.

## Current implementation

[gobl.go line 295](../../../../support/documents/gobl.go#L308), [invoice_prefills.go line 214](../../../../actions/invoice_prefills.go#L216)

## Formula and rounding

Correction prefills negate quantities. For nonempty corrections, run GOBL on the lines before adding payment records. A positive total with tax selects a debit. A negative or zero total retains the credit type. Dates and the original reference remain separate.

## Expected calculation and worked example

Copying a quantity of 2 at 50 into a correction gives −2 at 50 and a credit note.

## Edge cases

Check that a positive-only correction becomes a debit note.

## Tests

[czech_vat_regression_test.go line 47](../../../../support/documents/czech_vat_regression_test.go#L47), [czech_vat_matrix_test.go line 133](../../../../support/documents/czech_vat_matrix_test.go#L133), [gobl_test.go line 18](../../../../support/documents/gobl_test.go#L18).

[Scenario review](../../../../docs/calculations/document-audit.md) · 24 December 2026
