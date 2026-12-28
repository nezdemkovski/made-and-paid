# DE-44 · ECB payment reference rate

[Register](../../../README.md) · [Germany](../../../de.md) · [Document conversion](../vat/DE-25-foreign-currency-vat.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 28 December 2026

## Purpose

Record a reference valuation of a foreign payment for a German company when the actual local amount is unavailable. The ECB publishes rates for information and discourages their use for executing transactions. Confirm the local settlement value against the bank statement.

## Legal basis

[ECB reference rates](https://www.ecb.europa.eu/stats/policy_and_exchange_rates/euro_reference_exchange_rates/html/index.en.html) are foreign units per euro. Follow the [TARGET closing days](https://www.ecb.europa.eu/ecb/contacts/working-hours/html/index.en.html). This operational valuation has no effect on the monthly VAT conversion under [UStG § 16(6)](https://www.gesetze-im-internet.de/ustg_1980/__16.html).

## Current implementation

[Bundesbank client and cache](../../../../../support/tax/countries/de/bundesbank.go) · [Easter calendar](../../../../../support/tax/calendar/easter.go) · [Statement pairing](../../../../../actions/bank_pairing.go) · [Manual pairing form](../../../../../resources/js/features/bank/components/pairing-candidates.tsx) · [Payment provider](../../../../../support/tax/countries/de/payment_rates.go) · [Contract](../../../../../support/tax/country/country.go) · [Conversion](../../../../../actions/payment_accounts.go) · [Invoice](../../../../../actions/invoice_payments.go) · [Expense](../../../../../actions/expense_payments.go) · [Snapshot](../../../../../actions/payments.go) · [Storage](../../../../../database/migrations/2026_12_24_000029_payment_rate_evidence.go)

## Formula and rounding

Prefer a local bank amount, explicit local payment amount or applicable fixed rate. For an eligible foreign payment divide the signed amount by the published number of currency units per EUR using GOBL, rounded half away from zero at euro cents. Store the provider, publication date, original quote and local amount on each converted payment.

Use the payment day or the preceding publication day on weekends, New Year's Day, Good Friday, Easter Monday, 1 May and 25–26 December. The [Bundesbank statistics API](https://api.statistiken.bundesbank.de/rest/data/BBEX3/D.USD.EUR.BB.AC.000?startPeriod=2026-12-24&endPeriod=2026-12-24&detail=dataonly&format=sdmx_csv) republishes the ECB reference rate for each day. The application requests one currency and day, with the same client as the [monthly averages](../vat/DE-36-monthly-quote-publications.md). A published rate is cached for 365 days. A day without a rate and a failed request are not cached. The lookup covers payments from 2002. The stored provider is the ECB, because the rate is its own.

## Expected calculation and worked example

A Sunday payment of USD 15.15 uses the preceding Friday's example quote of USD 1.20 per EUR. The exact EUR 12.625 rounds to EUR 12.63. The original invoice and its tax valuation remain unchanged.

## Edge cases

Reject future dates, missing working-day quotes, unlisted currencies and provider errors unless an overriding value is available. The issuer can supply the actual EUR amount. During statement import, an otherwise eligible German foreign-currency match stays unpaired unless a fixed rate applies. This avoids fetching external data during automatic pairing. Manual pairing can use the ECB quote or a positive EUR amount for either direction. A failed manual conversion leaves the movement available for another attempt. No ECB fallback applies to invoices, recurring document issuance or advance tax documents. A payment remains a separate event.

## Tests

[Publication dates and payment evidence](../../../../../tests/feature/german_payment_rates_test.go) · [TARGET days, caching and publication](../../../../../support/tax/countries/de/payment_rates_test.go) · [Malformed answers](../../../../../support/tax/countries/de/monthly_rates_test.go) · [Advance documents](../../../../../tests/feature/company_currency_test.go)
