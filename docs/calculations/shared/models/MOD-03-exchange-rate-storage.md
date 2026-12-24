# MOD-03 · Exchange rate storage

[Register](../../README.md) · [Shared / models](../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Distinguish the storage ceilings for bank and document rates.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Documents](../../../../database/migrations/schema_documents.go#L57), [deals](../../../../database/migrations/schema_deals.go#L44), [bank](../../../../database/migrations/schema_bank.go#L37)

## Formula and rounding

Stored document and deal exchange rates allow 12 integer and 6 fractional digits. Bank rate storage allows 8 integer and 6 fractional digits. Calculations may carry more intermediate precision.

## Expected calculation and worked example

100,000,000.123456 fits a document rate but exceeds the eight whole digits of a bank rate.

## Edge cases

Check a seventh decimal place before persisting.

## Tests

Related workflow: [company_currency_cases_test.go](../../../../tests/feature/company_currency_cases_test.go). Coverage of the exact example and boundary above has not been established.
