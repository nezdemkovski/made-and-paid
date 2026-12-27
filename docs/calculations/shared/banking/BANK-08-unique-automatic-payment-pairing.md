# BANK-08 · Unique references and automatic payment pairing

[Register](../../README.md) · [Shared / banking](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 27 December 2026

## Purpose

Avoid applying a movement to an ambiguous or unrelated document.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[CAMT detail handling](../../../../support/statements/camt.go) · [matchTarget](../../../../actions/bank_pairing.go), [autoPair](../../../../actions/bank_pairing.go)

## Formula and rounding

With automatic pairing enabled for the relevant direction, match incoming funds to invoices and outgoing funds to expenses. Exclude drafts and deleted documents. Require exactly one eligible open document in the company and account currency with a positive balance, matching [normalized reference](../../countries/de/banking/DE-40-payment-reference.md) and eligible amount. Empty references and ambiguous matches disable automatic pairing.

German foreign-currency movements without a fixed rate remain unpaired pending a confirmed payment amount. See [DE-44](../../countries/de/banking/DE-44-ecb-payment-rate.md).

## Expected calculation and worked example

For a Czech issuer, an incoming EUR 100 movement with reference 00042 matches the only eligible open EUR invoice with reference 42 and 100 remaining.

## Edge cases

A free-text electronic reference such as “Invoices 12 and 34” cannot match Czech invoice 1234. Keep the movement unpaired and preserve the original text for manual reconciliation. Reimporting the same booking leaves it unpaired without creating another movement.

Mixed structured and unstructured remittance goes to manual reconciliation even when one creditor reference is present. Both messages remain available in the movement note.

Multiple referred documents, unsupported structured remittance and multi-transaction CAMT entries have no automatic matching key. In particular, two invoice numbers in structured data prevent an end-to-end ID from closing a third invoice. See [DE-42](../../countries/de/banking/DE-42-camt-053.md).

Add a second eligible invoice with the same amount and reference and verify no automatic match.

## Tests

[International imports](../../../../tests/feature/bank_international_test.go) · [CAMT ambiguity](../../../../support/statements/electronic_test.go)

See [bank pairing](../../../../tests/feature/bank_pairing_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
