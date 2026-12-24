# DOC-22 · Cumulative corrections

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show the original amounts after eligible prior and current adjustments.

## Legal basis

**Scope** Czech transactions, December 2026

[VAT Act § 45(1)](https://www.zakonyprolidi.cz/cs/2004-235#p45) requires identification of the original transaction, the reason and the changes in amounts. In the example the latest gross change is +12.10 even though the reconstructed running total is 108.90. The running total is additional information. A smaller database ID need not mean an earlier effective correction, particularly for backdated records.

## Current implementation

[InvoiceCorrectionSummary](../../../../actions/invoice_details.go#L124)

## Formula and rounding

Corrected base, VAT and total each equal original + prior corrections + current correction. Restrict to the same company, exclude drafts, deleted and cancelled documents and count only smaller IDs when the current ID is known.

## Expected calculation and worked example

An original total of 121, a prior correction of −24.20 and a current correction of 12.10 yield 108.90.

## Edge cases

Cancel the prior correction and check that the result becomes 133.10.

## Tests

Related scenarios: [test](../../../../tests/feature/correction_summary_test.go#L5).
