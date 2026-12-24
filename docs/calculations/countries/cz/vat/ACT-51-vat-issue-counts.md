# ACT-51 · VAT issue counts

[Register](../../../README.md) · [Czechia / vat](../../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Count all occurrences while restricting visible document links.

## Legal basis

**Review on 23 December 2026** · The count reports diagnostic occurrences, including warnings. [VAT Act § 73](https://www.zakonyprolidi.cz/cs/2004-235#p73) addresses deduction evidence. A missing supplier ID can suppress a row in this application, but the count cannot determine the number of legally invalid deductions. Visibility limits only affect the links displayed.

## Current implementation

[vatPeriodIssues](../../../../../actions/vat_statements.go#L404), [vatSummary](../../../../../actions/vat_statements.go#L433)

## Formula and rounding

VAT issue counts group by issue code across omitted and included documents. Every issue increments its count, but only visible document kinds add references. A count can therefore exceed the number of links.

## Expected calculation and worked example

Two occurrences of one code, only one visible, produce count 2 and one link.

## Edge cases

Omitted documents can still raise issues.

## Tests

Related scenarios: [test](../../../../../tests/feature/vat_statements_test.go#L194).
