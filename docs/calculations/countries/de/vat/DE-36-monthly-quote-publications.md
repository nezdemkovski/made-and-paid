# DE-36 · Monthly quote publications and scheduled import

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 28 December 2026

## Purpose

Stage new published currency observations without silently changing a previously issued document or filling an unpublished month.

## Legal basis

[UStG § 16(6)](https://www.gesetze-im-internet.de/ustg_1980/__16.html) and the [BMF data portal](https://www.bundesfinanzministerium.de/Datenportal/Daten/offene-daten/steuern-zoelle/umsatzsteuer-umrechnungskurse/umsatzsteuer-umrechnungskurse.html) describe monthly foreign currency conversion. See [DE-25](DE-25-foreign-currency-vat.md) for rate precedence, scope and rounding.

## Current implementation

[Publication ledger](../../../../../support/tax/countries/de/bmf.json) · [Lookup](../../../../../support/tax/countries/de/monthly_rates.go) · [Document rate selection](../../../../../actions/document_forms.go)

[Import and checks](../../../../../scripts/germandata/bmf.go) · [Download limits](../../../../../scripts/germandata/main.go) · [Scheduled pull request](../../../../../.github/workflows/german-reference-data.yml)

## Formula and rounding

For each closed month, record the exact foreign units per euro, the source URL and the date of the corresponding ministry letter from the [BMF table footnotes](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Umsatzsteuer/Umsatzsteuer-Umrechnungskurse/2026-12-01-umsatzsteuer-umrechnungskurse-2026.pdf?__blob=publicationFile&v=2#page=3). The application uses the company date and makes the monthly rate available from that letter date. This is a product rule for the bundled data. Publication checks do not round amounts.

A daily workflow looks for the BMF table once a closed month is missing. It reads the year’s CSV from the [BMF data portal](https://www.bundesfinanzministerium.de/Datenportal/Daten/offene-daten/steuern-zoelle/umsatzsteuer-umrechnungskurse/umsatzsteuer-umrechnungskurse.html), keeps every recorded month unchanged and adds complete new months. It stops when a recorded quote changes, a month disappears, the month columns or currency rows change shape, or a month lists fewer than 25 currencies. New months take the date the workflow first saw them as `published_on`, which is never earlier than the letter. The reviewer may set the letter date from the table footnotes. The workflow opens or updates one pull request and never merges it.

The [VAT worksheet](DE-39-vat-recognition-dates.md) reads the original foreign units per EUR for receipts and advances, independently of daily bank conversions.

## Expected calculation and worked example

The January 2026 USD quote was 1.1738. On 1 February the January lookup returns no automatic quote. On 2 February it returns 0.8519338899301414 EUR per USD.

## Edge cases

The snapshot ends in November 2026. A missing month or currency has no automatic quote. To add a month, review the scheduled pull request against the complete official table. Investigate corrections separately before changing historical data. The BMF site answered automated requests with HTTP 503 on 28 December 2026. If the workflow keeps failing that way, save the year’s CSV in a browser and run `go run ./scripts/germandata bmf -file <csv> -source <official URL>` for the same checks. The updater tests use a table in the PDF layout (Land, Währung, Januar to Dezember) built from the recorded quotes, because no official CSV could be downloaded for this change. Recheck the issue, payment and advance examples in [DE-25](DE-25-foreign-currency-vat.md).

## Tests

[Publication dates and reciprocal rates](../../../../../support/tax/countries/de/monthly_rates_test.go) · [Import, revisions and layout changes](../../../../../scripts/germandata/bmf_test.go) · [Invoice form before and after publication](../../../../../tests/feature/german_rates_test.go)
