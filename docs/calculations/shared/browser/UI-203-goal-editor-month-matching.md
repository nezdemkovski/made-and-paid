# UI-203 · Goal editor month matching

[Register](../../README.md) · [Browser and templates](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 at `8e85d69`

## Purpose

Preserve the correct month and notes when replacing planned values with a server suggestion.

## Legal basis

This is a product rule for the user interface.

## Current implementation

[Exact decimal predicates](../../../../resources/js/lib/amount.ts) · [Initial values, prefill and submission](../../../../resources/js/features/reports/components/goals-editor.tsx#L30)

## Formula and rounding

On initial load, recognize zero by its decimal text and display it as an empty amount. Send the selected basis and the [whole percentage adjustments](../display/UI-02-goal-percentage-input.md) to request a plan. For each existing row, take the first suggestion whose month number matches and replace only income and expenses. Submit empty amounts as "0" and whitespace-only notes as null. The server owns [plan rounding](../reports/REP-16-suggested-monthly-plan.md).

## Expected calculation and worked example

Suppose January has a note and February has income 80. A response containing only January income 2,200 and expenses 380 updates those two January values, keeps the note and leaves February at 80.

## Edge cases

An empty suggestion list leaves all months unchanged. Missing plan data marks the prefill as failed. Matching uses the month number even when the response order differs.

## Tests

[Annual planning workflow](../../../../tests/e2e/tests/reports.spec.ts#L244) checks prefill and saving. It does not isolate a reordered or incomplete response.
