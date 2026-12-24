# DE-42 · CAMT.053 booked entries and ambiguous references

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Preview and import account statement entries into a selected bank ledger.

## Legal basis

See [Bundesbank technical specifications](https://www.bundesbank.de/resource/blob/762808/9d5a8253401970b6b1a1a01d5f5f07c6/mL/anlage-technische-spezifikation-bbk-abruf-elektronischen-kontoinformationen-version-1-2-data.pdf). The importer handles a subset of statement messages.

## Current implementation

[Parser](../../../../../support/statements/electronic.go) · [Pairing and import](../../../../../actions/bank_pairing.go) · [Preview](../../../../../resources/js/features/bank/components/statement-import.tsx) · [Format](../../../../../models/bank_movement.go) · [Browser format](../../../../../resources/js/types/bank.ts)

## Formula and rounding

Read a single statement in a camt.053.001 namespace. Require booked entries in account currency. Match the IBAN when configured. Credit is positive, debit negative. Use booking date, including the local calendar date in a timestamp. Reject excess precision. Keep one movement per entry. Use the account servicer reference for duplicate detection or a content fingerprint and occurrence index within the account and format.

## Expected calculation and worked example

A EUR 100 credit, two credits of 35 and 65, a reversed debit of 100 and a fee of 2.50 yield five bookings. A repeated upload adds none.

## Edge cases

Keep ambiguous structured references in the movement note so separate bookings remain distinguishable on replay. Multiple structured references or multiple unstructured messages without a structured reference leave the movement for manual pairing, even when an end-to-end ID exists. Repeated servicer IDs within one file or conflicts with earlier bookings fail preview and import under [BANK-06](../../../shared/banking/BANK-06-statement-import-counts.md).

Single transactions prefer a structured creditor reference, then one remittance line, then an end-to-end ID. Reversals and multi-transaction batches omit the pairing key. Reconcile grouped payments, fees and refunds manually. Never mix overlapping file formats for the same period.

Connected feeds require a separate provider decision. Compare a regulated account information provider with direct EBICS onboarding. Review consent, revocation, available accounts, booking identifiers, backfill, outage recovery and bank coverage before connecting. See the [Bundesbank PSD2 glossary](https://www.bundesbank.de/en/tasks/payment-systems/psd2/psd2-glossary-775962). This workflow imports files only.

## Tests

[Format boundaries](../../../../../support/statements/electronic_test.go) · [International statement scenarios](../../../../../tests/feature/bank_international_test.go)
