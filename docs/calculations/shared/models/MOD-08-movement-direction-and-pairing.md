# MOD-08 · Movement direction and pairing

[Register](../../README.md) · [Shared / models](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Identify imported bank entries that still need matching.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Incoming and Unpaired](../../../../models/bank_movement.go#L76)

## Formula and rounding

Incoming means amount strictly above zero. An imported movement needs pairing if explicitly unpaired or marked paired with neither an invoice nor an expense payment remaining. Manual movements never satisfy this predicate.

## Expected calculation and worked example

A positive imported movement with both previous payment links removed is incoming and needs pairing.

## Edge cases

A manual entry does not qualify as unpaired.

## Tests

Related scenarios: [pairing tests](../../../../tests/feature/bank_pairing_test.go).
