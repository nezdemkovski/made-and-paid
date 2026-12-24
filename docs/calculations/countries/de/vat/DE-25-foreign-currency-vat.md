# DE-25 · Foreign currency VAT

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Partial

**Last verified** 24 December 2026 for conversion with a supplied rate

**Code reviewed** 24 December 2026

## Purpose

Reconcile a foreign-currency invoice with its local tax bands for a German issuer reporting in EUR.

## Legal basis

[UStG § 16(6)](https://www.gesetze-im-internet.de/ustg_1980/__16.html) generally uses the BMF monthly average for the month of supply or receipt of an advance before supply. The tax office can allow documented daily rates. Special schemes have separate conversion rules. This review covers the arithmetic of an ordinary invoice. The application cannot confirm that a supplied rate is the permitted rate for the tax period.

## Current implementation

[Document rate](../../../../../support/documents/calculate.go) · [Currency conversion](../../../../../support/tax/documents/currency.go) · [Local totals](../../../../../support/documents/totals.go) · [Country profile](../../../../../support/tax/countries/de/de.go)

## Formula and rounding

For USD to EUR, the quote represents EUR per USD. The German module uses the shared GOBL conversion. Take the converted tax bands and totals at EUR precision. Apply a separate payable rounding adjustment only if one was present on the source invoice.

## Expected calculation and worked example

With a synthetic rate of 0.9137, the test invoice totals USD 454.67. Its converted bases of EUR 282.00 and 74.62 give EUR 53.58 at 19% and EUR 5.22 at 7%. EUR 356.62 net plus EUR 58.80 tax equals EUR 415.42.

## Edge cases

Rounding a converted gross amount alone can differ from recomputing the bands. The configured local currency can also differ from EUR. In that case the stored local totals alone cannot supply German EUR tax values.

## Tests

[USD invoice and both EUR bands](../../../../../tests/feature/international_documents_test.go#L40) · [German VAT rounding](../../../../../support/documents/german_vat_test.go)
