# DE-25 · Foreign currency VAT

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Verified

**Last verified** 27 December 2026 for ordinary EUR conversion with published January–November 2026 quotes

**Code reviewed** 27 December 2026

## Purpose

Reconcile a foreign-currency invoice with its local tax bands for a German issuer reporting in EUR.

## Legal basis

[UStG § 16(6)](https://www.gesetze-im-internet.de/ustg_1980/__16.html) generally uses the BMF monthly average for the month of supply or receipt of an advance before supply. The tax office can allow documented daily rates. Special schemes have separate conversion rules. The [BMF table through November 2026](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Umsatzsteuer/Umsatzsteuer-Umrechnungskurse/2026-12-01-umsatzsteuer-umrechnungskurse-2026.pdf?__blob=publicationFile&v=2) quotes foreign units for one euro. The checked snapshot has 29 currencies and eleven months. December is blank. The application cannot determine whether a manual or fixed rate has been authorised.

## Current implementation

[Published monthly quotes](../../../../../support/tax/countries/de/monthly_rates.go) · [Quote selection](../../../../../actions/document_forms.go) · [Invoice](../../../../../actions/invoice_build.go) · [Advance](../../../../../actions/invoice_payments.go) · [Recurring issue](../../../../../actions/generators.go) · [Invoice form](../../../../../resources/js/features/invoices/components/invoice-form.tsx) · [Expense form](../../../../../resources/js/features/expenses/components/expense-form.tsx)

[GOBL conversion](../../../../../support/tax/documents/currency.go) · [Document rate storage](../../../../../database/migrations/2026_12_24_000023_preserve_document_rates.go)

[Publication checks](DE-36-monthly-quote-publications.md) · [Monthly ledger](../../../../../support/tax/countries/de/bmf.json)

## Formula and rounding

For a German issuer, use the supply date or, when omitted, the issue date. For a tax document on an advance use the receipt date. EUR returns one. A positive entered rate takes precedence, then an applicable company rate, then the monthly quote. A manually entered rate supports six decimal places. For an automatic quote Q, GOBL divides 1 by Q to 16 decimal places. The document stores this EUR-per-unit value. A submitted value with extra precision must match the published reciprocal. Reopening an invoice does not reinterpret a six-place manual rate as a monthly quote.

GOBL converts the invoice and recomputes tax bands at EUR precision. Convert any separate payable rounding adjustment once. PostgreSQL uses the stored rate for partial settlements. The normal bank payment lookup stays separate from the VAT table. For receipts under Ist and advances under Soll, the [return worksheet](DE-39-vat-recognition-dates.md) converts the allocated foreign amounts using the payment month.

## Expected calculation and worked example

For a January supply invoiced in December, 1 EUR = 1.1738 USD. USD 117,380 net converts at 0.8519338899301414 to EUR 100,000.00. VAT at 19% is EUR 19,000.00. A payment of USD 58,690 leaves EUR 69,000.00 outstanding. Manually entering 0.851934 instead gives EUR 100,000.01 net. In February the same EUR 100,000.00 base corresponds to USD 118,240.

## Edge cases

Confirm the actual tax point. Before the ministry letter date the monthly quote is unavailable. The current month, a future date, an unlisted currency or a month outside this snapshot has no automatic quote. Supply a permitted rate or add the next published table. A recurring run cannot silently reuse the previous month's quote. Approved cash accounting uses the receipt month under § 16(6). Cash accounting, special schemes, authority approval, live publication updates and the legal suitability of a user override are outside the verified scope. The June CZK rate of 24.208 gives exactly EUR 0.625 for CZK 15.13 and EUR 12,500,000.625 for CZK 302,600,015.13. Both round up to the next cent. The reciprocal is finite precision. Very large figures at exact half-cent boundaries may differ from direct division.

## Tests

[Published month and currency boundaries](../../../../../support/tax/countries/de/monthly_rates_test.go) · [Supply month, missing quote, partial payment and manual precedence](../../../../../tests/feature/german_rates_test.go) · [Receipt month](../../../../../tests/feature/company_currency_test.go) · [Two converted bands and ordinary payments](../../../../../tests/feature/international_documents_test.go)
