# DE-18 · Payment and issuance warnings

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Warn before a payment creates a German document with a missing seller identifier.

## Legal basis

[UStG § 14](https://www.gesetze-im-internet.de/ustg_1980/__14.html) and [UStDV § 34a](https://www.gesetze-im-internet.de/ustdv_1980/__34a.html) govern invoice particulars. The timing of this application warning is a product choice.

## Current implementation

[invoice.go](../../../../../models/invoice.go) · [invoice_payments.go](../../../../../actions/invoice_payments.go) · [invoice-values.ts](../../../../../resources/js/features/invoices/lib/invoice-values.ts) · [invoice-payment-dialog.tsx](../../../../../resources/js/features/invoices/components/invoice-payment-dialog.tsx) · [invoice-form.tsx](../../../../../resources/js/features/invoices/components/invoice-form.tsx) · [bulk-bar.tsx](../../../../../resources/js/features/bulk/components/bulk-bar.tsx) · [Index.tsx](../../../../../resources/js/pages/Invoices/Index.tsx) · [Show.tsx](../../../../../resources/js/pages/Invoices/Show.tsx) · [tax-number-due.ts](../../../../../resources/js/features/settings/lib/tax-number-due.ts)

## Formula and rounding

Combine the [missing ID check](DE-02-issue-warning-and-export-refusal.md) with the proforma follow-up. A paid final invoice needs settlement. A tax document needs a VAT payer. A draft or no follow-up requires no issuance warning. The dialog defaults to paid for a same-direction payment covering the balance, compared as exact decimal strings. The server validates payment direction and determines the actual follow-up.

## Expected calculation and worked example

For a EUR 100 outstanding proforma and a paid-final follow-up, EUR 99 leaves the switch off. EUR 101 enables it and shows the warning when both supported identifiers are missing.

## Edge cases

An opposite-sign payment cannot cover this balance. A manual switch overrides the default. Mixed-sign advance bands can prevent automatic tax-document issuance even when the warning appeared.

## Tests

[company-country.spec.ts](../../../../../tests/e2e/tests/company-country.spec.ts) · [invoice_advances_test.go](../../../../../tests/feature/invoice_advances_test.go)
