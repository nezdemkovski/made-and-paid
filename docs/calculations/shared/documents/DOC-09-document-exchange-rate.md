# DOC-09 · Document exchange rates, date changes and proforma payments

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 27 December 2026

## Purpose

Keep a usable conversion rate when creating or editing a document.

## Legal basis

**Scope** Czech transactions, December 2026

Under [VAT Act § 4(8)](https://www.zakonyprolidi.cz/cs/2004-235#p4), the applicable rate follows the date of the tax obligation. Consider a business using same-day ČNB rates, without a fixed rate. An invoice draft for EUR 100 net at 21% moves from [2 January 2026](https://www.cnb.cz/en/financial-markets/foreign-exchange-market/central-bank-exchange-rate-fixing/central-bank-exchange-rate-fixing/daily.txt?date=02.01.2026) to [12 January 2026](https://www.cnb.cz/en/financial-markets/foreign-exchange-market/central-bank-exchange-rate-fixing/central-bank-exchange-rate-fixing/daily.txt?date=12.01.2026), including the tax point. The invoice update now requires a new quote or an available fixed rate when that date changes. When the effective date changes, the browser clears even a saved foreign quote and requests the corresponding rate. A deliberately submitted override remains the caller’s assertion.

## Current implementation

[Invoice date selection](../../../../actions/invoice_build.go#L153) · [Rate precedence](../../../../actions/document_forms.go#L312) · [Provider availability](../../../../actions/capabilities.go)

[Date changes](../../../../resources/js/features/invoices/components/invoice-form.tsx#L143) · [Daily lookup](../../../../resources/js/lib/document-form.ts#L32)

## Formula and rounding

The effective date is the supply date, or the issue date when the supply date is absent. A positive entered rate takes precedence. Manual rates allow six decimal places. A more precise value must match the issuer’s monthly quote.

When the currency stays the same, an invoice edit keeps the saved rate unless the effective date changes and the issuer has a daily or monthly provider. A changed date can cross a fixed period even within one month. Resolve a new rate from the applicable fixed period, then the issuer’s published monthly quote. If neither exists, return `DOCUMENT_EXCHANGE_RATE_REQUIRED`. For daily rates the caller supplies the new quote. Estimates retain same-currency reuse.

When a payment creates an advance tax document or a final invoice with an explicit supply date, use the quote for the relevant date. If no quote is available and the issuer has neither a daily nor a monthly provider, retain the saved proforma rate. The local payment amount does not determine the invoice rate.

## Expected calculation and worked example

EUR 100 net at 21% moves from 24.170 to 24.285. Without a fresh quote or fixed rate, the patch fails and preserves 2 January. With 24.285, the new base is CZK 2,428.50 and VAT is 509.99.

A US issuer records a EUR 100 proforma at USD 1.10 per EUR. With no provider or fixed quote, a 3 November supply date and a 4 November payment produce a USD 110 local invoice total.

## Edge cases

A supplied rate needs its own date and policy evidence. An internal neutral rate of one does not establish a valid quote.

## Tests

[document_amounts_regression_test.go:31](../../../../tests/feature/document_amounts_regression_test.go#L31), [cnb_test.go:39](../../../../support/tax/countries/cz/cnb/cnb_test.go#L39).

[January to February quote change](../../../../tests/e2e/tests/invoice-vat-evidence.spec.ts#L111) replaces 24.285 with 25.15.

[Monthly quotes, fixed periods, missing quotes and manual rates](../../../../tests/feature/document_rates_test.go) · [Payment conversion preserves the invoice rate](../../../../tests/feature/invoice_payments_test.go#L297)

[Supply date and saved proforma rate](../../../../tests/feature/invoice_advances_test.go)
