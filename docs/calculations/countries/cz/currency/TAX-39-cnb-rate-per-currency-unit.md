# TAX-39 · ČNB rate per currency unit

[Register](../../../README.md) · [Czechia / currency](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026 · [Scenario corrections](../../../reviews.md#scenario-corrections)

## Purpose

Normalize a published quote to one unit of foreign currency.

## Legal basis

[ČNB fixing policy](https://www.cnb.cz/en/financial-markets/foreign-exchange-market/central-bank-exchange-rate-fixing/central-bank-exchange-rate-fixing/) extends daily fixings over intervening weekends and [Czech holidays](https://www.zakonyprolidi.cz/cs/2000-245). This check covers the current calendar and daily quotes.

## Current implementation

[Easter calendar](../../../../../support/tax/calendar/easter.go) · [readRate](../../../../../support/tax/countries/cz/cnb/cnb.go#L41)

## Formula and rounding

Divide the quote by the published unit count and rescale to six places. Reject future tables, gaps over seven days and any intervening working day through the requested day.

## Expected calculation and worked example

1.227 per 1,000 IDR gives 0.001227 CZK. The 4 December 2026 publication applies on Sunday 6 December and expires on Monday 7 December.

## Edge cases

Include Easter, Christmas and the year boundary. A valid table without the requested currency differs from a stale or malformed table.

## Tests

[cnb_test.go](../../../../../support/tax/countries/cz/cnb/cnb_test.go) · [rate_matrix_test.go](../../../../../support/tax/countries/cz/cnb/rate_matrix_test.go)
