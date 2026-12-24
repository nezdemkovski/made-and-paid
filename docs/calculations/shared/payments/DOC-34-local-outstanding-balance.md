# DOC-34 · Local outstanding balance

[Register](../../README.md) · [Shared / payments](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Value the remaining debt at the document rate.

## Legal basis

**Scope** Czech transactions, December 2026

[Accounting Act § 24(2)](https://www.zakonyprolidi.cz/cs/1991-563#p24) and [§ 24c](https://www.zakonyprolidi.cz/cs/1991-563#p24c) distinguish transaction valuation and closing valuation for covered foreign balances. The example’s EUR 50 outstanding remains CZK 1,250 at the document rate. At an applicable closing rate of 26 it would be 1,300. This figure tracks the original document value and cannot serve as a closing revaluation or a realized exchange difference.

## Current implementation

[remaining_local](../../../../database/migrations/schema_money.go#L47)

## Formula and rounding

P is the [sum of payments](DOC-32-booked-payment-total.md). D is total less advances.

If document balance is zero, local remaining is zero. Otherwise R(local total − R((advances + P) × document rate)). Expenses use zero advances. Individual payments’ stored local amounts are excluded.

R rounds to the result currency’s precision. R₀ rounds to a whole unit.

## Expected calculation and worked example

A EUR 100 invoice totaling CZK 2,500 at 25 with EUR 20 advanced and EUR 30 paid leaves CZK 1,250.

## Edge cases

Check that full settlement forces local zero despite a conversion rounding difference.

## Tests

Related workflow: [payment_currency_test.go](../../../../tests/feature/payment_currency_test.go). Coverage of the exact example and boundary above has not been established.
