# DE-36 · Monthly quote lookup

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 28 December 2026

## Purpose

Look up the published monthly average without changing an issued document or filling an unpublished month.

## Legal basis

[UStG § 16(6)](https://www.gesetze-im-internet.de/ustg_1980/__16.html) and the [BMF data portal](https://www.bundesfinanzministerium.de/Datenportal/Daten/offene-daten/steuern-zoelle/umsatzsteuer-umrechnungskurse/umsatzsteuer-umrechnungskurse.html) describe monthly foreign currency conversion. The monthly averages published by the BMF decide. See [DE-25](DE-25-foreign-currency-vat.md) for rate precedence, scope and rounding.

## Current implementation

[Month rule](../../../../../support/tax/countries/de/monthly_rates.go) · [Bundesbank client and cache](../../../../../support/tax/countries/de/bundesbank.go) · [Document rate selection](../../../../../actions/document_forms.go) · [Worksheet quotes](../../../../../actions/german_vat.go)

## Formula and rounding

The BMF site has no API and refuses automated requests. The application reads the average of the ECB reference rates for one currency and month from the [Bundesbank statistics API](https://api.statistiken.bundesbank.de/rest/data/BBEX3/M.USD.EUR.BB.AC.A02?startPeriod=2026-01&endPeriod=2026-01&detail=dataonly&format=sdmx_csv). The answer gives foreign units per euro. No amount is rounded here.

A month is requested once it has ended on the company date. The first published answer is cached for 365 days, so later lookups send no request. A missing month, an unlisted currency and a failed request are not cached. An answer for another currency or month, more than one row, unknown columns or a value that is not positive counts as a failed request.

On 28 December 2026, 318 of the 319 BMF quotes for January to November 2026 equalled these averages. NOK in March 2026 was 11.1657 at the BMF and 11.1658 here. Enter the BMF rate by hand when the last decimal differs. A manual rate has six decimals of EUR per unit, so large amounts can differ by cents.

The [VAT worksheet](DE-39-vat-recognition-dates.md) reads the original foreign units per EUR for receipts and advances, independently of daily bank conversions.

## Expected calculation and worked example

The January 2026 USD quote is 1.1738. On 31 January the lookup returns no quote and sends no request. From 1 February it returns 0.8519338899301414 EUR per USD as soon as the Bundesbank lists the month.

## Edge cases

The average can appear before the BMF letter. Compare it with the letter before filing. During an outage a document needs an entered or fixed rate. The [VAT worksheet](DE-39-vat-recognition-dates.md) excludes the affected receipts and asks for a review until the next successful request. A later revision reaches the application when the cache entry expires or the cache is cleared. Saving an existing document with its stored rate and the same currency and month sends no request.

## Tests

[Requests, caching, outages and unexpected answers](../../../../../support/tax/countries/de/monthly_rates_test.go) · [Invoice form, outage and worksheet recovery](../../../../../tests/feature/german_rates_test.go)
