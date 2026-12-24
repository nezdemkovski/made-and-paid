# UI-210 · Contact payment delay label

[Register](../../README.md) · [Browser and templates](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Describe how the average payment date compares to the due date.

## Legal basis

This is a display rule.

## Current implementation

[Contact overview](../../../../actions/contact_details.go#L110) · [Signed label](../../../../resources/js/features/subjects/components/subject-detail.tsx#L99)

## Formula and rounding

Use the rounded day count from [REP-34](../reports/REP-34-average-payment-delay.md). A positive count means late and a negative count means early. Send the magnitude to the localized day count. Zero displays the on-time label.

## Expected calculation and worked example

A server result of −3 displays three days before the due date. A result of 3 displays three days after it.

## Edge cases

Null hides the entire label. Supplier and customer labels change the subject of the sentence without changing the sign.

## Tests

[Contact overview tests](../../../../tests/feature/contact_details_test.go#L45) check server counts for customers and suppliers. The localized early and zero labels need independent browser assertions.
