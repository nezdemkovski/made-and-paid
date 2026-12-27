# DE-36 · Monthly quote publication checks

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 27 December 2026

## Purpose

Stage new published currency observations without silently changing a previously issued document or filling an unpublished month.

## Legal basis

[UStG § 16(6)](https://www.gesetze-im-internet.de/ustg_1980/__16.html) and the [BMF data portal](https://www.bundesfinanzministerium.de/Datenportal/Daten/offene-daten/steuern-zoelle/umsatzsteuer-umrechnungskurse/umsatzsteuer-umrechnungskurse.html) describe monthly foreign currency conversion. See [DE-25](DE-25-foreign-currency-vat.md) for rate precedence, scope and rounding.

## Current implementation

[Publication ledger](../../../../../support/tax/countries/de/bmf.json) · [Lookup](../../../../../support/tax/countries/de/monthly_rates.go) · [Document rate selection](../../../../../actions/document_forms.go)

## Formula and rounding

For each closed month, record the exact foreign units per euro, the source URL and the date of the corresponding ministry letter from the [BMF table footnotes](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Umsatzsteuer/Umsatzsteuer-Umrechnungskurse/2026-12-01-umsatzsteuer-umrechnungskurse-2026.pdf?__blob=publicationFile&v=2#page=3). The application uses the company date and makes the monthly rate available from that letter date. This is a product rule for the bundled data. Publication checks do not round amounts.

The [VAT worksheet](DE-39-vat-recognition-dates.md) reads the original foreign units per EUR for receipts and advances, independently of daily bank conversions.

## Expected calculation and worked example

The January 2026 USD quote was 1.1738. On 1 February the January lookup returns no automatic quote. On 2 February it returns 0.8519338899301414 EUR per USD.

## Edge cases

The snapshot ends in November 2026. A missing month or currency has no automatic quote. To add a month, compare the complete official table with the ledger, preserve existing months and submit the new entry for review. Investigate corrections separately before changing historical data. Recheck the issue, payment and advance examples in [DE-25](DE-25-foreign-currency-vat.md).

## Tests

[Publication dates and reciprocal rates](../../../../../support/tax/countries/de/monthly_rates_test.go) · [Invoice form before and after publication](../../../../../tests/feature/german_rates_test.go)
