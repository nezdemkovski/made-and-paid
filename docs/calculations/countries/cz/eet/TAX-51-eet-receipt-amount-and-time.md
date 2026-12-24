# TAX-51 · EET receipt amount and time

[Register](../../../README.md) · [Czechia / eet](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026 · [Scenario corrections](../../../reviews.md#scenario-corrections)

## Purpose

Serialize a signed CZK amount and the original transaction instant.

## Legal basis

**Scope** EET 2.0, published for 2027

[§ 17](https://www.zakonyprolidi.cz/cs/2026-180#p17) and [interface 1.2b §§ 3.3.3.11–12](https://eet.gov.cz/assets/cs/cmsmedia/pro-vyvojare/EET_popis_rozhrani_v1.2b_EN.pdf#page=25) require transaction-local time with zone and signed CZK with exactly two places, magnitude below 100 million.

The original instant is passed to the sender as well as the payment builder.

## Current implementation

[Payment](../../../../../support/tax/countries/cz/eet/eet.go#L63) · [eet.go](../../../../../actions/eet.go) · [eet.go](../../../../../support/eet/eet.go)

## Formula and rounding

Supply GOBL with the absolute amount and refund flag. Reject fractions smaller than one haléř and absolute amounts of 100 million or more. Before signing, serialize the original instant in Europe/Prague with its offset and seconds.

## Expected calculation and worked example

On 31 October 2027, 00:30 UTC and 01:30 UTC both display as 02:30, with +02:00 and +01:00 respectively. A refund of 200 serializes as −200.00.

## Edge cases

The check starts with the stored transaction instant. Accuracy of the original event time is a separate issue.

## Tests

[clock_test.go](../../../../../support/tax/countries/cz/eet/clock_test.go) · [eet_test.go](../../../../../support/tax/countries/cz/eet/eet_test.go)
