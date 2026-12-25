# DE-36 · Monthly quote publication checks

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Stage new published currency observations without silently changing a previously issued document or filling an unpublished month.

## Legal basis

[UStG § 16(6)](https://www.gesetze-im-internet.de/ustg_1980/__16.html) and the [BMF data portal](https://www.bundesfinanzministerium.de/Datenportal/Daten/offene-daten/steuern-zoelle/umsatzsteuer-umrechnungskurse/umsatzsteuer-umrechnungskurse.html) describe monthly foreign currency conversion. See [DE-25](DE-25-foreign-currency-vat.md) for rate precedence, scope and rounding.

## Current implementation

[Scheduled check](../../../../../.github/workflows/bmf.yml) · [Import](../../../../../scripts/update-bmf.py) · [Publication ledger](../../../../../support/tax/countries/de/bmf.json) · [Lookup](../../../../../support/tax/countries/de/monthly_rates.go) · [Closed months](../../../../../actions/document_forms.go)

## Formula and rounding

The scheduled comparison runs on the fifth and tenth day of the month. It requests the CSV for the year of the last closed month, including December at year rollover. It reads a German semicolon table with January through the target month in calendar order, decimal commas and ISO codes. Reject nonpositive, missing or duplicate quotes, unexpected columns and any difference from an existing month. Preserve the source URL, raw CSV SHA-256 and exact decimal strings for new months. The original January–November 2026 snapshot cites the PDF from which it was transcribed. No conversion or rounding occurs during import. The [VAT worksheet](DE-39-vat-recognition-dates.md) reads the original foreign units per EUR for receipts and advances, independently of daily bank conversions.

A changed snapshot fails the read-only comparison with a reviewable diff. Run `python3 scripts/update-bmf.py` locally and release the reviewed snapshot. If portal discovery fails, save the official CSV and run `python3 scripts/update-bmf.py --file /path/to/data.csv --source "$BMF_CSV_URL" --period YYYY-MM`. Compare the URL, year, full table and digest with the ministry publication. Record intentional corrections separately and review existing documents before changing historical data.

## Expected calculation and worked example

Starting with January through October 2026, importing the November table adds USD 1.1064 for one euro in November. Repeating the import leaves the existing source and values intact. A change to January's 1.1738 USD halts the import.

## Edge cases

The bundled rates end in November 2026. A later closed month needs a published rate and a reviewed release. An open month has no automatic invoice rate. An explicit permitted rate or company override remains available. The BMF site returned an HTTP 503 human verification page during development. Portal discovery and the live CSV layout still require a successful check. The parser tests replay a reconstructed table from the reviewed PDF values.

## Tests

[Append, replay, rejection and missing data](../../../../../scripts/test_bmf.py) · [All embedded observations](../../../../../support/tax/countries/de/monthly_rates_test.go) · [Exact half cent, large values, missing period, payments and overrides](../../../../../tests/feature/german_rates_test.go)
