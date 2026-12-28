# DOC-08 · Exchange rate lookup by issuer

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 27 December 2026

## Purpose

Select the available quote for converting to local currency.

## Legal basis

**Scope** Czech transactions, December 2026

[Accounting Act § 24c](https://www.zakonyprolidi.cz/cs/1991-563#p24c) and [§ 24d(1–5)](https://www.zakonyprolidi.cz/cs/1991-563#p24d) permit an eligible entity to set a fixed transaction rate from the first day of a defined period. That period ends no later than its accounting period. [VAT Act § 4(8)](https://www.zakonyprolidi.cz/cs/2004-235#p4) requires the rate applicable on the obligation date. A saved rate can correctly take precedence within its period. The application now accepts an inclusive start and end on the saved rate. It does not collect the entity’s accounting-period boundaries or verify how the operator derived the fixed rate.

## Current implementation

[Document lookup](../../../../actions/document_forms.go#L231), [provider availability](../../../../support/tax/country/profile.go), [monthly provider](../../../../support/tax/countries/de/monthly_rates.go), [exchange_rates.go:77](../../../../actions/exchange_rates.go#L77), [2026_12_24_000003_bound_fixed_exchange_rates.go:9](../../../../database/migrations/2026_12_24_000003_bound_fixed_exchange_rates.go#L9).

[Period storage](../../../../database/migrations/2026_12_24_000010_preserve_fixed_rate_periods.go) · [Period selector](../../../../resources/js/pages/ExchangeRates/Index.tsx)

## Formula and rounding

Local currency returns 1. Match the company and currency and use a fixed rate only within both dates, or with both dates absent. An undated lookup checks the company day. Outside the fixed period, a dated lookup uses the issuer’s registered provider. Czech companies can look up a daily ČNB fixing through today. A fixing expires at the next Czech working day. German companies can look up a published [monthly average from the Bundesbank](../../countries/de/vat/DE-25-foreign-currency-vat.md). Other companies receive no automatic quote without a provider. The [payment lookup](../payments/DOC-30-local-value-of-a-payment.md) skips monthly document rates.

## Expected calculation and worked example

A fixed rate of 24.285 from 12 to 31 January 2026 prices EUR 100 at CZK 2,428.50 on both endpoints. Without a supplied rate the invoice API rejects 2 January and 1 February. The [2 January fixing](https://www.cnb.cz/en/financial-markets/foreign-exchange-market/central-bank-exchange-rate-fixing/central-bank-exchange-rate-fixing/daily.txt?date=02.01.2026) of 24.170 would give 2,417.00.

## Edge cases

Existing unbounded rates remain in effect. A company can save consecutive periods for a currency. A lock on the account serializes checks of new or edited periods. An unbounded rate occupies every day. Add a new period to retain earlier rates. Editing or deleting a record still changes lookup history. The migration cannot restore settings overwritten before installation. A reversed period fails without changing the saved value.

## Tests

[banking_test.go:259](../../../../tests/feature/banking_test.go#L259), [banking_test.go:138](../../../../tests/feature/banking_test.go#L138), [cnb_test.go:39](../../../../support/tax/countries/cz/cnb/cnb_test.go#L39).

[Adjacent periods and overlap rollback](../../../../tests/feature/banking_test.go#L277) · [Invoice date change](../../../../tests/e2e/tests/invoice-vat-evidence.spec.ts#L111).

[Issuer isolation and source names](../../../../tests/feature/document_rates_test.go) · [Settings search](../../../../tests/e2e/tests/company-country.spec.ts)
