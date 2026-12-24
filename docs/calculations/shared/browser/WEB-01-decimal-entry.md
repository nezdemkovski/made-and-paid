# WEB-01 · Decimal entry

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep decimal text usable across input conventions.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[amount.ts:1](../../../../resources/js/lib/amount.ts#L1), [movement-form.tsx:64](../../../../resources/js/features/bank/components/movement-form.tsx#L64), [account-forms.tsx:86](../../../../resources/js/features/bank/components/account-forms.tsx#L86), [Index.tsx:68](../../../../resources/js/pages/BankAccounts/Index.tsx#L68)

## Formula and rounding

Decimal input removes whitespace, changes the first comma to a dot and removes a trailing dot. Accept an optional minus and at least one leading digit, without exponent or plus sign. Invalid input falls back to caller text or trimmed text or zero. Opening balances use this default. Movements preserve invalid text.

## Expected calculation and worked example

Entering “1 234,50” produces “1234.50”.

## Edge cases

Try a leading plus sign and confirm the caller’s fallback.

## Tests

Related workflow: [currency-precision.spec.ts](../../../../tests/e2e/tests/currency-precision.spec.ts). Coverage of the exact example and boundary above has not been established.
