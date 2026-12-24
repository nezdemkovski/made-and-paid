# WEB-58 · Account identifiers

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Give similar accounts a short recognizable identifier.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Index.tsx:70](../../../../resources/js/pages/Bank/Accounts/Index.tsx#L70), [Overview.tsx:99](../../../../resources/js/pages/Bank/Overview.tsx#L99), [Index.tsx:295](../../../../resources/js/pages/BankAccounts/Index.tsx#L295)

## Formula and rounding

Split bank and cash accounts, then active and inactive banks. Use the account prefix before slash or IBAN, discard whitespace and show its last four characters.

## Expected calculation and worked example

Account “123 456 789/0800” yields the last four digits 6789 after removing the bank code and spaces.

## Edge cases

Check the IBAN fallback when the account number is absent.

## Tests

Related workflow: [bank-settings.spec.ts](../../../../tests/e2e/tests/bank-settings.spec.ts). Coverage of the exact example and boundary above has not been established.
