# TAX-50 · EET reversal amount

[Register](../../../README.md) · [Czechia / eet](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026 · [Scenario corrections](../../../reviews.md#scenario-corrections)

## Purpose

Reverse the original recorded sale without recalculating the invoice.

## Legal basis

**Scope** EET 2.0, published for 2027

[§ 8](https://www.zakonyprolidi.cz/cs/2026-180#p8) and [GFŘ § 7.4, pp. 50–51](https://eet.gov.cz/assets/cs/cmsmedia/Metodicky_pokyn_EET_2-0_verze_1-0.pdf#page=50) cover full and partial refunds, errors and failed anticipated payments.

[Act §§ 16–17](https://www.zakonyprolidi.cz/cs/2026-180#p16) require the transaction time. An earlier refund needs its actual instant.

## Current implementation

[recordEetStorno](../../../../../actions/eet.go#L405) · [invoices.go](../../../../../actions/invoices.go) · [cancelledinvoices.go](../../../../../handlers/cancelledinvoices/cancelledinvoices.go) · [cancelledinvoices.go](../../../../../handlers/api/cancelledinvoices/cancelledinvoices.go) · [Show.tsx](../../../../../resources/js/pages/Invoices/Show.tsx)

For a fiscalized negative correction, [recordEetSale](../../../../../actions/eet.go) writes the signed correction total at the supplied transaction instant. A full [cancellation](../../../../../actions/invoices.go) follows the separate reversal path.

## Formula and rounding

On full cancellation negate the original recorded sale once. Use the supplied RFC 3339 refund instant or the cancellation instant for an immediate refund. Reject an earlier time than the original sale or a future time. Wait for confirmation before sending.

## Expected calculation and worked example

A full refund at 10:00 entered at 11:00 retains 10:00 with the supplied UTC offset. A recorded sale of 1,210 reverses to −1,210.

## Edge cases

A cancellation represents a full reversal. A VAT payer uses signed correction documents for partial refunds. The [original invoice actions](../../../../../models/invoice.go) prevent a later full cancellation in this workflow. Two refunds of 242 and 968 against 1,210 retain distinct instants and produce −242 and −968. The original cannot then generate a second −1,210. [GFŘ pp. 50–51](https://eet.gov.cz/assets/cs/cmsmedia/Metodicky_pokyn_EET_2-0_verze_1-0.pdf#page=51) treats the messages as independent. The issuer must substantiate each refund. The calculation does not cap all possible corrections at the invoice total or infer refunds outside the app.

## Tests

[eet_test.go](../../../../../tests/feature/eet_test.go) · [Refund workflow](../../../../../tests/e2e/tests/eet.spec.ts)
