# DOC-23 · Payment split across VAT rates

[Register](../../README.md) · [Shared / payments](../../documents.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026

## Purpose

Allocate a payment without losing minor units.

## Legal basis

**Scope** Czech transactions, December 2026

[VAT Act § 20a(2–3)](https://www.zakonyprolidi.cz/cs/2004-235#p20a) requires sufficient knowledge of the supply, rate and place. [§ 36(2)](https://www.zakonyprolidi.cz/cs/2004-235#p36) uses the received amount less VAT. The [GFŘ guidance on advances, page 5](https://financnisprava.gov.cz/assets/cs/prilohy/d-seznam-dani/Informace_GFR_k_20a.pdf#page=5) illustrates why an unspecified allocation across differently taxed supplies can leave the tax point undetermined. A pro rata split fits a contract specifying that proportion. A specified single rate now directs the payment to that band. Other splits still require manual review, especially when the underlying supply is unknown. The currency rounding and residual allocation below are product decisions. The Czech guidance does not prescribe a tie-break between rates.

## Current implementation

[SplitPayment](../../../../support/tax/documents/allocations.go#L36) allocates the remaining gross amounts before the tax document is issued.

[invoice_payments.go:346](../../../../actions/invoice_payments.go#L346), [invoice_payments.go:449](../../../../actions/invoice_payments.go#L449), [split.go:20](../../../../support/documents/split.go#L20).

## Formula and rounding

When recording a proforma payment that immediately creates a tax document, advance_vat_rate selects one existing band whose gross covers the payment. Reject an unknown or insufficient band. For a contractual proportional allocation, first subtract previously documented amounts from each gross band. Skip zero weights, use a single 0% row when none remain and reject mixed signs.

Work in the supplied band order using payment magnitude. For each nonfinal band, round the original payment times its share of total gross to the currency scale, half away from zero. Never allocate more than the payment left. For payments up to the total gross, also cap the share at the current band balance and allocate at least the amount that cannot fit in later bands. The final band takes the balance. Restore the payment sign on every row. An overpayment can exceed a band balance.

## Expected calculation and worked example

The proforma has gross amounts of 12,100 at 21% and 2,240 at 12%. A payment of 1,120 earmarked at 12% gives base 1,000 and VAT 120 with no 21% allocation.

For gross balances of EUR 120, 110, 105.50 and 1, each of the first three provisional shares of EUR 0.02 rounds to one cent. The first two consume the payment. The other rows receive zero. Reversing the order can change which rows receive a cent.

## Edge cases

[Remaining gross per rate](DOC-55-remaining-advance-by-vat-rate.md) covers the input boundaries.

Subtract the gross already allocated to that rate on active tax documents for this pro forma. After allocating 1,120 of 2,240 at 12%, another 1,120 fits and 1,120.01 is rejected before the transaction commits. A later manual tax document also uses the remaining amounts. After two payments of 1,120 the next 12,100 goes entirely to 21%, yielding 10,000 base and 2,100 VAT. For a supply that is not sufficiently identified, recording unspecified_advance with no follow-up keeps the payment out of this split and blocks subsequent issuance against that unclassified receipt.

## Tests

[Signed splits, currency precision and near-full payments](../../../../support/tax/documents/allocations_test.go#L56) · [Two tiny receipts followed by the full balance](../../../../tests/feature/document_amounts_regression_test.go#L179)

[document_amounts_regression_test.go:55](../../../../tests/feature/document_amounts_regression_test.go#L55), [allocations_test.go:28](../../../../support/tax/documents/allocations_test.go#L28).

[Unspecified receipt](../../../../tests/feature/cash_records_test.go#L83).
