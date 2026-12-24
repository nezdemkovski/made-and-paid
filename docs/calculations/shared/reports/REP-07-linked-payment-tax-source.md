# REP-07 · Linked payment tax source

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Choose the VAT budget for a specific payment.

## Legal basis

**Review on 24 December 2026** · Czech rules in force in December 2026.

[VAT Act § 20a(2)–(3)](https://www.zakonyprolidi.cz/cs/2004-235#p20a) makes a sufficiently specified advance taxable on receipt. Under [§ 37(b)](https://www.zakonyprolidi.cz/cs/2004-235#p37), CZK 121 gross at 21% includes 121 − 121 / 1.21 = 21 VAT. [§ 37a](https://www.zakonyprolidi.cz/cs/2004-235#p37a) removes previously taxed bases at settlement. A linked tax document carrying 21 correctly isolates this advance.

The filer determines whether the goods or service, VAT rate and place of supply are known at receipt. For a Czech VAT pro forma without follow-up, mark the receipt as unspecified if any is unknown. This keeps the cash in reports with zero allocated VAT and prevents advance tax document issuance. Otherwise the pro forma estimate assumes a specified advance in proportion to the document. A linked tax document takes precedence.

## Current implementation

[paymentVAT](../../../../actions/report_payments.go#L15), [NetPayments](../../../../support/reportquery/payments.go#L24), [pro forma follow-up](../../../../actions/invoice_payments.go#L382), [SplitLocalPayment](../../../../support/tax/reports/payments.go#L22), [linked tax document](../../../../support/reportquery/payments.go#L37) · [report_ledger.go](../../../../actions/report_ledger.go)

[Classification](../../../../actions/invoice_payments.go#L229) · [Storage](../../../../database/migrations/2026_12_24_000015_mark_unspecified_advances.go) · [Original payment amounts](../../../../support/reportquery/payments.go#L42) · [Payment dialog](../../../../resources/js/features/invoices/components/invoice-payment-dialog.tsx)

## Formula and rounding

For an unlinked positive pro forma with a specified supply, cap cumulative receipts in the original invoice currency between zero and the gross total. Round their share of document VAT to the currency precision. Subtract the rounded share before this payment. Convert that difference to local currency using the ratio of booked local to original payment, rounding at the local currency precision. For a linked payment use its tax document. Ordinary invoice payments retain VAT-first allocation.

## Expected calculation and worked example

A 242 pro forma including 42 VAT paid in two calendar years in equal parts reports 100 net and 21 VAT in each year.

## Edge cases

With EUR 242 gross and EUR 42 VAT at an invoice rate of 25, two EUR 121 receipts at 26 and 27 allocate CZK 546 and 567. The second payment does not exhaust an artificial invoice-date CZK ceiling. For a CZK 121 receipt marked unspecified, report the full 121 as net cash. A later specified receipt of 121 linked to a tax document at 21% contributes 100 net and 21 VAT. This split describes booked cash. Verification assumes the classification at receipt is correct. Earlier receipts retain the previous proportional assumption. This cash split does not establish a statutory conversion rate or a non-proportional allocation. Use linked tax documents to establish the actual tax treatment.

## Tests

[Unspecified and linked receipts](../../../../tests/feature/cash_records_test.go#L83) · [Browser](../../../../tests/e2e/tests/invoice-vat-evidence.spec.ts#L143)

[Two exchange rates across calendar years](../../../../tests/feature/cash_records_test.go#L73) · [Linked multi-rate settlement](../../../../tests/feature/reports_test.go#L582)

[cash_records_test.go](../../../../tests/feature/cash_records_test.go) · [payments_test.go](../../../../support/tax/reports/payments_test.go)
