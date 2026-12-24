# TAX-49 · EET sale amount

[Register](../../../README.md) · [Czechia / eet](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026 · [Scenario corrections](../../../reviews.md#scenario-corrections)

## Purpose

Choose the amount submitted when an invoice is fiscalized.

## Legal basis

**Scope** EET 2.0, published for 2027

[Act §§ 4–7, 16–17](https://www.zakonyprolidi.cz/cs/2026-180#p16) and [GFŘ guidance, pp. 14, 17, 51](https://eet.gov.cz/assets/cs/cmsmedia/Metodicky_pokyn_EET_2-0_verze_1-0.pdf#page=14). For covered payments, record the payment by receipt or an earlier payment instruction. Advances and balances are assessed individually. Voluntary and early reporting are possible.

Fiscalizing a final invoice covers its balance after applied advances.

## Current implementation

[recordsInEet](../../../../../actions/eet.go#L345) · [conversion.go](../../../../../support/tax/reports/conversion.go) · [invoice_build.go](../../../../../actions/invoice_build.go)

At issuance, the [invoice form](../../../../../resources/js/features/invoices/components/invoice-form.tsx) accepts an earlier payment or instruction time with a UTC offset. [Submission](../../../../../resources/js/features/invoices/lib/invoice-values.ts) excludes this value from previews and autosaved drafts. [Recording](../../../../../actions/eet.go) uses the supplied instant or issuance time. A malformed or future instant rolls back issuance. A previously recorded sale keeps its time.

## Formula and rounding

Queue one nonzero sale per eligible issued invoice. With an applied advance, convert the remaining signed payable at the invoice rate to CZK and round to two places. Otherwise use the local invoice total.

## Expected calculation and worked example

1,210 less an applied advance of 484 produces 726. A zero balance queues no sale.

## Edge cases

An invoice represents a single selected payment or anticipated balance. The issuer decides which receipts require reporting. Determine the advance and balance separately under [GFŘ p. 14](https://eet.gov.cz/assets/cs/cmsmedia/Metodicky_pokyn_EET_2-0_verze_1-0.pdf#page=14). The balance calculation is independent of whether the advance required reporting. Issuance does not reconstruct multiple payment methods or submit separate messages for installments. Exchange-rate eligibility must be verified independently.

## Tests

[eet_test.go](../../../../../tests/feature/eet_test.go)

[Signed envelope, timestamp rejection, foreign currency and settled advances](../../../../../tests/feature/eet_test.go) · [Switch and time input](../../../../../tests/e2e/tests/eet.spec.ts)
