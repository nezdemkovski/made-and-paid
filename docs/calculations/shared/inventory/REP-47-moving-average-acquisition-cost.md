# REP-47 · Moving average acquisition cost

[Register](../../README.md) · [Shared / inventory](../../reports.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated inputs

**Code reviewed** 24 December 2026 · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Update inventory cost after each receipt in movement order.

## Legal basis

**Review on 24 December 2026** · Czech rules in force in December 2026.

[Accounting Act § 25(4) and (5)(a)](https://www.zakonyprolidi.cz/cs/1991-563#p25) permits weighted averages for like inventory and includes directly related acquisition costs. [Decree 500/2002 § 49(1)–(3)](https://www.zakonyprolidi.cz/cs/2002-500#p49) includes attributable freight, duty and insurance, requires consistent use within the analytical account and prescribes at least monthly calculation. Updating on every receipt meets that frequency.

## Current implementation

[Receipt form](../../../../resources/js/features/expenses/components/expense-form.tsx#L708) · [Stock synchronization](../../../../actions/inventory_moves.go#L599) · [Movement order](../../../../support/tax/inventory/inventory.go#L56) · [Receipt cost](../../../../support/tax/inventory/valuation.go#L32)

## Formula and rounding

Process opening movements first, then dates and IDs within each group. Add quantity × local net unit price plus the line’s declared total additional acquisition cost in company currency. The movement unit price has five decimals. Divide accumulated cost by positive quantity with eight extra decimal places on the numerator. For a receipt covering a shortage, carry only the remaining units at the incoming cost including their share of the allocation.

## Expected calculation and worked example

Two units at CZK 100 and one at 130 plus a separate freight service of 30 give an average of (200 + 130 + 30) / 3 = 120 when 30 is allocated to the stock line. The supplier bill remains 160. Reallocating only 15 gives a carrying amount of 345.

## Edge cases

Allocate documented costs once across receipts. No allocation is inferred from service names. Unallocated freight leaves the example average at 110. Reconcile separate bills and avoid entering costs already included in the unit price. Manual receipts require a unit price including those costs.

## Tests

[Whole receipt and shortage](../../../../support/tax/inventory/valuation_test.go#L82) · [Supplier bill and edited allocation](../../../../tests/feature/inventory_test.go#L674) · [Browser edit](../../../../tests/e2e/tests/inventory.spec.ts#L554)
