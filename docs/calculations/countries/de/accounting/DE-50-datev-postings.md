# DE-50 · DATEV monthly postings

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Partial

**Last verified** 28 December 2026 for the EXTF structure, local reconciliation and the 2027 accounts and tax keys

**Code reviewed** 28 December 2026

## Purpose

Prepare a reviewable calendar-month batch for the accountant. The ZIP contains an EXTF file, invoice PDF renders, available expense attachments and a JSON reconciliation manifest.

## Legal basis

This is an interchange format. See the [DATEV header](https://developer.datev.de/de/file-format/details/datev-format/format-description/header), [batch fields](https://developer.datev.de/de/file-formats/details/datev-format/format-description/booking-batch), [sample data](https://developer.datev.de/de/file-format/details/datev-format/format-description/sample-data), [SKR03](https://www.datev.de/web/de/shop/produkt-details/kontenrahmen-datev-skr-03-11174) and [input tax keys](https://www.datev.de/dnlexom/v2/content/files/st11592191627_de.pdf#page=47). Confirm chart, period, VAT treatment and personal accounts with the accountant before import. Independent import in DATEV and approval of the mappings remain open.

## Current implementation

[Domestic input review](DE-53-domestic-input-review.md) · [Supplier check](../../../../../support/tax/countries/de/accounting/input_vat.go) · [GOBL posting bands](../../../../../support/tax/countries/de/accounting/postings.go)

[Invoice appearance](../../../../../actions/appearance.go) · [Company numbering](../../../../../database/migrations/2026_12_24_000030_datev_accounts.go) · [Issuer and document selection, evidence and ZIP](../../../../../actions/german_accounting.go) · [Posting rules and EXTF writer](../../../../../support/tax/countries/de/accounting/datev.go) · [Download](../../../../../handlers/accountingreports/accountingreports.go)

The export takes a repeatable-read snapshot of the monthly documents, correction references, company numbering, registration note, appearance and receipt metadata before requesting PDFs. The EXTF posting and correction PDF use the same original invoice number from this snapshot. The PDF also uses the original issue date captured there. The database transaction ends before rendering. If attachment content becomes unavailable, retry the export after checking the source. A new receipt added during rendering belongs to the next export.

## Formula and rounding

Select issued invoices and expenses by issue date for a German account in a [supported year](../../../../../support/tax/countries/de/accounting/years.go), currently 2025 to 2027. Skip drafts, cancelled or deleted invoices, deleted expenses and pro formas. The calendar year starts on 1 January. Format version 700, category 21, batch version 13 uses four-digit nominal accounts, Windows-1252, semicolons and CRLF. Each VAT band gives one absolute gross amount in EUR and a debit or credit on the personal account. Negative amounts reverse that side. Corrections include the original number. Use the existing GOBL gross and VAT bands. Confirm VAT to the cent by rounding gross × rate ÷ (100 + rate) half away from zero. Require signed band totals to equal the document total exactly.

| Posting | SKR03 | SKR04 | BU |
|---|---|---|---|
| 19% sale | 8400 | 4400 | Automatic |
| 7% sale | 8300 | 4300 | Automatic |
| Declared small business sale | 8192 | 4184 | Blank |
| General business cost | 4900 | 6300 | 0009 for fully deductible 19%, 0008 for 7%, blank without input tax |

For domestic small-business sales under § 19(1) from 1 January 2025, use the accounts in the [DATEV accounting release notes](https://apps.datev.de/myupdates/delivery/products/del.delivery.765/product/del.delivery.765_product.27206). The [2027 charts](https://wissensplattform.apps.datev.de/help/document/0907818) (SKR03 and SKR04, both marked “Gültig für 2027”) keep 8192/4184, 8400/4400, 8300/4300 and 4900/6300 with the same labels. The [2027 tax key table](https://wissensplattform.apps.datev.de/help/document/0907055) keeps key 8 for 7% and key 9 for 19% input VAT, box 66. None of these accounts is among the [accounts retired in 2027](https://wissensplattform.apps.datev.de/help/document/1029365). The [header format](https://developer.datev.de/de/file-format/details/datev-format/format-description/header) still uses version 700 and format version 13. The 2026 charts confirm [SKR03 account 8192](https://www.datev.de/content/dam/markenassets/themen-und-produktgruppen/zielgruppen/mandant/unternehmer/branche/bau/11174%20SKR03%20BilrUg.pdf#page=26) and [SKR04 account 4184](https://www.datev.de/content/dam/markenassets/themen-und-produktgruppen/zielgruppen/mandant/unternehmer/branche/bau/11175%20SKR04%20BilrUg.pdf#page=14).

For 2025 to 2027, check the proposed revenue account when a small-business invoice explicitly excludes a sale from [§ 19 turnover](https://www.gesetze-im-internet.de/ustg_1980/__19.html). The exclusion alone cannot establish the VAT treatment. A EUR 100 sale still posts once to 8192 or 4184. Its document in `reconciliation.json` carries a `Review` message. An unset class or `outside_cz` leaves the message absent.

## Expected calculation and worked example

A credit reducing two gross bands by EUR 119 and EUR 107 credits customer 10015 twice for company contact number 15. SKR04 offsets 4400 and 4300. Its contribution to sales is −226.00. An expense for the same contact uses supplier 70015.

## Edge cases

A batch containing a 5% sale or a gross amount of EUR 0.001 fails even when the sum of all bands matches the document total. The batch retains no rows from the rejected document.

For VAT payers, check each purchase band before export. A foreign or missing supplier country stops the download even when positive and negative VAT cancel or a taxable amount rounds to zero VAT. See [DE-53](DE-53-domestic-input-review.md).

Personal account numbers use 10000 or 70000 plus a company-specific ordinal (1–29999). The migration numbers existing contacts by ascending ID per German company. Each new contact receives the next number under a transaction lock. Deleting a contact leaves its number reserved. Verify any contacts merged since the original posting. Verify against the client's ledger before import. All expenses use a general expense proposal. Reclassify specific costs. Foreign currencies, unsupported taxes, advance settlements, partial deductions, invalid references, missing personal accounts and unreconciled amounts stop export. Source files are limited to 128 MiB per batch. A missing expense attachment leaves an empty file list. Reconcile all manifest amounts, names and evidence including separately retained original electronic invoices. PDF renders reflect current application output. The draft file creates no DATEV connection, import acknowledgement or evidence of submission.

## Tests

[Signed purchase bands, rounded VAT and supplier review](../../../../../tests/feature/german_input_vat_test.go)

[Correction reference during concurrent edits](../../../../../tests/feature/datev_snapshot_test.go)

[Accounting boundaries](../../../../../support/tax/countries/de/accounting/exports_test.go)

[Both charts, signs, tax keys and malformed references](../../../../../support/tax/countries/de/accounting/accounting_test.go) · [Actual ZIP and cash comparison](../../../../../tests/feature/german_accounting_test.go) · [January 2027 batch](../../../../../tests/feature/german_year_change_test.go)
