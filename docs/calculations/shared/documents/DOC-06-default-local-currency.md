# DOC-06 · Default local currency

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Choose a working currency from the company country.

## Legal basis

**Scope** Czech transactions, December 2026

[Accounting Act § 24a](https://www.zakonyprolidi.cz/cs/1991-563#p24a) allows CZK and, for eligible entities, a functional currency of EUR, USD or GBP. The Czech country default yields CZK even for an eligible business keeping EUR accounts. This default is useful for Czech VAT amounts under [VAT Act § 29(1)(l)](https://www.zakonyprolidi.cz/cs/2004-235#p29). It cannot determine the entity’s chosen accounting currency.

## Current implementation

[DefaultCurrency](../../../../support/tax/regimes/currency.go#L13)

## Formula and rounding

Choose the GOBL regime currency, then MR→MRU, VE→VES or SL→SLE, then the regional currency. Return EUR with a false match flag on failure.

## Expected calculation and worked example

A German company receives EUR and a Czech company receives CZK.

## Edge cases

Check the false match flag when an unknown region falls back to EUR.

## Tests

See [empty drafts in a zero-decimal currency](../../../../support/documents/calculate_test.go#L13).

Related scenarios: [test](../../../../support/tax/regimes/regimes_test.go#L55).
