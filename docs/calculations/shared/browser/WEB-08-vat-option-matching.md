# WEB-08 · VAT option matching

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Keep the selected rate visible when available rates change.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Exact decimal predicates](../../../../resources/js/lib/amount.ts) · [vat-rate-select.tsx:4](../../../../resources/js/components/common/vat-rate-select.tsx#L4), [vat-rate-select.tsx:26](../../../../resources/js/components/common/vat-rate-select.tsx#L26), [expense-vat-fields.tsx:131](../../../../resources/js/features/vat-reporting/components/expense-vat-fields.tsx#L131), [Documents.tsx:236](../../../../resources/js/pages/Settings/Documents.tsx#L236)

## Formula and rounding

Match VAT options by canonical decimal text after removing redundant integer and fractional zeros and preserve an unmatched selection. Without positive options accept a numeric 0–100 rate with any step. Blank deduction share becomes null, blank default VAT stays empty.

## Expected calculation and worked example

A selected rate of “12.00” matches the option “12” without adding a duplicate.

## Edge cases

Clear deduction share and check that it becomes null.

## Tests

Related workflow: [vat.spec.ts](../../../../tests/e2e/tests/vat.spec.ts). Coverage of the exact example and boundary above has not been established.
