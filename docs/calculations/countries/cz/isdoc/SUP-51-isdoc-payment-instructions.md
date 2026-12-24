# SUP-51 · ISDOC payment instructions

[Register](../../../README.md) · [Czechia / isdoc](../../../support.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` and the working tree

## Purpose

Write the local payable when the invoice has a payment deadline.

## Legal basis

**Scope** ISDOC 6.0.2

The [ISDOC schema](https://isdoc.cz/6.0.2/doc-en/isdoc-invoice-6_0_2_xsd) allows several Payment elements. [ISDOC 6.0.2](https://isdoc.cz/6.0.2/doc/isdoc.html) A.6 defines payable after rounding and deposits. Two domestic instalments of 605 due on 15 December 2026 and 15 January 2027 now retain their own dates and amounts. The application form supplies one date. The denomination of a foreign PaidAmount is not independently specified by the schema annotation.

## Current implementation

[isdoc.go line 356](../../../../../support/tax/countries/cz/isdoc/isdoc.go#L356)

## Formula and rounding

With a single due date emit the nonzero local payable. For multiple dates require populated dates and amounts in invoice currency whose sum equals payable. Allocate local payable by the amount shares and assign the residual to the last date. Reject incomplete or unreconciled schedules. Apply the credit sign once.

## Expected calculation and worked example

With a 15 December due date and CZK 605 payable, the payment block contains PaidAmount 605.00.

## Edge cases

Check that a missing due date suppresses the payment block even with a nonzero balance.

## Tests

[protocol_test.go line 48](../../../../../support/tax/countries/cz/isdoc/protocol_test.go#L57), [invoice_test.go line 47](../../../../../support/tax/countries/cz/isdoc/invoice_test.go#L47).

[Scenario review](../../../../../docs/calculations/document-audit.md) · 24 December 2026
