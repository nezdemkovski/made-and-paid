# DOC-33 · Outstanding amounts and overpayments

[Register](../../README.md) · [Shared / payments](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Expose the remaining debt without turning an overpayment into a negative balance.

## Legal basis

**Scope** Czech transactions, December 2026

Under [Civil Code § 1908](https://www.zakonyprolidi.cz/cs/2012-89#p1908) performance discharges the debt. [§ 1932](https://www.zakonyprolidi.cz/cs/2012-89#p1932) and [§ 1933](https://www.zakonyprolidi.cz/cs/2012-89#p1933) can affect application of a payment to principal or multiple debts. For a single principal of 100 and a payment of 110, zero remains due and 10 is unallocated. The displayed excess does not determine a refund entitlement. A credit of −100 paid at −110 also displays zero excess under the sign-specific rule.

## Current implementation

[createMonetaryColumns](../../../../database/migrations/schema_money.go#L26)

## Formula and rounding

P is the [sum of payments](DOC-32-booked-payment-total.md). D is total less advances.

For an invoice D = total − advances. Remaining = R(max(0, D − P)) for D ≥ 0, otherwise R(min(0, D − P)). Overpayment is zero for D < 0, otherwise R(max(0, P − D)). Expense remaining = R(max(0, total − P)).

R rounds to the result currency’s precision. R₀ rounds to a whole unit.

## Expected calculation and worked example

An invoice of 150 with 50 in advances and 110 paid has zero remaining and 10 overpaid.

## Edge cases

Check that a refund due of −100 with −40 paid retains −60 remaining.

## Tests

Related scenarios: [test](../../../../tests/feature/payment_currency_test.go#L8).
