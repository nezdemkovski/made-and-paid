# ACT-21 · Statement preview and candidate order

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Bound preview size and prioritize plausible payment matches.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[preview](../../../../actions/bank_pairing.go#L132), [PairingCandidates](../../../../actions/bank_pairing.go#L425)

## Formula and rounding

Statement preview returns up to ten rows but reports the full parsed row count. Manual pairing ranks eligible same-currency candidates first by matching nonempty [normalized reference](../../countries/de/banking/DE-40-payment-reference.md), then by absolute difference between remaining and absolute movement, due date with missing dates last, then ID. Return up to 30.

## Expected calculation and worked example

A statement with 17 rows shows ten and reports 17. A reference match ranks before a closer amount without that reference.

## Edge cases

Tied amounts with missing due dates sort after dated candidates.

## Tests

See [bank pairing](../../../../tests/feature/bank_pairing_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
