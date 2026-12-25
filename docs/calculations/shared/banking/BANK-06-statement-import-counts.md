# BANK-06 · Statement identity and import counts

[Register](../../README.md) · [Shared / banking](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 25 December 2026

## Purpose

Separate new movements from duplicates and summarize pairing outcomes.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Bank identifiers](../../../../support/statements/electronic.go) · [CAMT detail handling](../../../../support/statements/camt.go) · [ImportStatementData](../../../../actions/bank_pairing.go), [autoPair](../../../../actions/bank_pairing.go)

## Formula and rounding

Duplicates = parsed rows − inserted rows. Deduplicate by bank account and external ID. [CAMT.053](../../countries/de/banking/DE-42-camt-053.md) and [MT940](../../countries/de/banking/DE-43-mt940.md) have separate identifiers. Excess currency precision aborts the import. Count paired and unpaired states separately for new movements. If automatic pairing is disabled for that direction, the movement is imported with neither state and increments neither counter.

## Expected calculation and worked example

Of 10 parsed rows, 8 inserted with pairing enabled for every row and 3 paired yield 2 duplicates and 5 new unpaired movements.

## Edge cases

A single CAMT transaction can supply a transaction ID when the entry has no usable servicer reference. Each source has its own identity namespace. With the same amount, date and remittance, TX-A, TX-B and a repeat of TX-B yield two new movements and one duplicate.

For CAMT.053, MT940 and mapped CSV transaction IDs, reject any bank ID repeated in the same file. On replay the booking date, signed amount, reference, counterparty name and account, and note must match the stored movement. Electronic preview checks the same account as import. CSV checks run after column mapping. Import checks again while holding the account lock before creating the statement. A collision stops the entire file. See [DE-40](../../countries/de/banking/DE-40-payment-reference.md) for historical CSV overlaps.

For a grouped CAMT entry, compare the ordered transaction details in the movement note. Two same-day EUR 100 batches covering different invoices produce two movements. Uploading the first again yields one duplicate. Changing its remittance under an existing servicer ID aborts the file before any movements are written.

## Tests

[International imports](../../../../tests/feature/bank_international_test.go) · [CAMT ambiguity](../../../../support/statements/electronic_test.go)

See [bank](../../../../tests/feature/bank_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
