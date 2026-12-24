# UI-02 · Goal percentage input

[Register](../../README.md) · [Shared / display](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Convert adjustment percentages to whole numbers before requesting a plan.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Whole percentage parameters](../../../../handlers/goals/goals.go) · [Plan amounts](../../../../actions/report_goals.go) · [editor](../../../../resources/js/features/reports/components/goals-editor.tsx#L60)

## Formula and rounding

Allow a prefill request only with whole percentages or empty fields. Pass the original signed digit strings to the server integer query fields. Empty fields send zero. The server applies the adjustments through the monthly report calculation.

## Expected calculation and worked example

Income 12.9 disables prefill. Replacing it with 12 and entering −4 for expenses sends 12 and −4 without truncation.

## Edge cases

A blank field sends zero rather than requesting the server default for an omitted parameter.

## Tests

Related workflow: [reports.spec.ts](../../../../tests/e2e/tests/reports.spec.ts). The prefill scenario checks rejection of 10.75 and acceptance of 10.
