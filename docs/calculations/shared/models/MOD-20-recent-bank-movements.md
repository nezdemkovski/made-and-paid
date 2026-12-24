# MOD-20 · Recent bank movements

[Register](../../README.md) · [Shared / models](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Give each account its own recent history.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Overview](../../../../handlers/bankoverview/bankoverview.go#L14), [selection](../../../../actions/bank.go#L152)

## Formula and rounding

The bank overview selects the latest ten movements per account by descending payment date then descending movement ID. Two accounts with 14 and 3 movements contribute 10 + 3 rows.

## Expected calculation and worked example

Accounts with 14 and 3 entries show 10 and 3 respectively.

## Edge cases

Equal payment dates use descending ID.

## Tests

Related scenarios: [test](../../../../tests/feature/bank_test.go#L213).
