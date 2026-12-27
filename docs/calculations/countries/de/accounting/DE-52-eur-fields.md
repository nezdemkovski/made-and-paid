# DE-52 · EÜR field assignment

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Partial

**Last verified** 27 December 2026 for receipt fields 111, 119, 112, 103 and 140 on the 2025 and 2026 forms

**Code reviewed** 28 December 2026

## Purpose

Group [cash payments](DE-51-eur-cash-timing.md) by the applicable Anlage EÜR fields. Preserve a payment ledger for manual reconciliation.

## Legal basis

Compare the BMF forms for [2025](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Einkommensteuer/2025-08-29-anlage-EUER-2025.pdf?__blob=publicationFile) and [2026](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Einkommensteuer/2026-09-01-anlage-EUER-2026.pdf?__blob=publicationFile&v=3). Input VAT eligibility needs supporting evidence under [UStG § 15](https://www.gesetze-im-internet.de/ustg_1980/__15.html).

## Current implementation

[Domestic input review](DE-53-domestic-input-review.md) · [Supplier check](../../../../../support/tax/countries/de/accounting/input_vat.go)

[Annual selection and tags](../../../../../actions/german_accounting_eur.go) · [Year-specific worksheet](../../../../../support/tax/countries/de/accounting/eur.go) · [Form lines by year](../../../../../support/tax/countries/de/accounting/years.go)

The payment query reads category tags together with the recorded VAT and cash amounts. An edit that changes the category and VAT together cannot mix versions within one export.

## Formula and rounding

Use the seller snapshot for small business status and the expense's saved VAT status for deductible VAT. Aggregate signed cents without another rounding step. Add one of the following EUR tags to the expense. Untagged expenses retain a separate review amount. Unknown or conflicting EUR tags stop export.

| Source | Field | 2025 line | 2026 line | 2027 line |
|---|---|---|---|---|
| Small business | 111 | 12 | 12 | open |
| Taxed sales | 112 | 15 | 15 | open |
| Exempt, non-taxable, 0% and reverse-charge sales | 103 | 16 | 16 | open |
| Output VAT | 140 | 17 | 17 | open |
| EUR-280 telecommunications | 280 | 43 | 44 | open |
| EUR-194 legal and accounting | 194 | 46 | 47 | open |
| EUR-228 ongoing IT | 228 | 50 | 51 | open |
| EUR-229 office supplies | 229 | 51 | 52 | open |
| EUR-224 advertising | 224 | 54 | 55 | open |
| Input VAT | 185 | 57 | 58 | open |
| EUR-183 other unrestricted costs | 183 | 60 | 61 | open |

A search of the BMF site on 28 December 2026 found no Anlage EÜR 2027. The latest form is the [2026 edition of 1 September 2026](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Einkommensteuer/2026-09-01-anlage-EUER-2026.pdf?__blob=publicationFile&v=3). For 2027 the worksheet leaves the line column empty. Its first row says the form is not published and asks the filer to check the field numbers against the 2026 form. The page shows the same note in every interface language. Add the 2027 lines once the BMF publishes the form.

## Expected calculation and worked example

Both forms ask for a subset of line 12 on line 13, field 119. It covers non-taxable turnover and the exclusions in [UStG § 19(2), sentence 1 nos. 1 and 2 and sentence 2](https://www.gesetze-im-internet.de/ustg_1980/__19.html). Check the underlying transaction before filing.

A small business marks a EUR 100 sale as excluded from turnover. The payment stays in field 111 and contributes EUR 100 to surplus once. The Prüfung column in `Zahlungen.csv` prompts a manual check of field 119 alongside any § 11 timing warning. The worksheet leaves field 119 to the filer. Only an explicit `domestic_excluded` classification on a small-business invoice triggers this prompt. A missing class or `outside_cz` does not.

For other sales, use field 112 when the invoice has a nonzero VAT rate. Check the original lines for zero rates too, as lines outside VAT can be absent from the tax breakdown. Mixed taxable and exempt sales require review before download.

EUR 1,900 at 7% and a credit of EUR 700 at 19% contribute EUR 133 and −133 in VAT. Full payment puts EUR 1,200 in field 112 and zero in field 140. A separate EUR 0.02 sale at 19% also belongs in 112 even though its VAT rounds to zero.

A small business collects EUR 80 and pays EUR 17.01 for paper tagged EUR-229. Field 111 is 80.00, field 229 is 17.01 and provisional surplus is 62.99.

## Edge cases

For VAT payers, check each purchase band before export. A foreign or missing supplier country stops the download even when positive and negative VAT cancel or a taxable amount rounds to zero VAT. See [DE-53](DE-53-domestic-input-review.md).

Check every field before transfer, including zero VAT classifications, changes of status and input tax eligibility. Add adjustments for assets, depreciation, withdrawals, restricted expenses, VAT authority payments or refunds and missing transactions separately. The worksheet covers selected fields only. It does not transmit data to ELSTER or estimate personal income tax.

## Tests

[Accounting boundaries](../../../../../support/tax/countries/de/accounting/exports_test.go)

[Changing form lines and conflicting categories](../../../../../support/tax/countries/de/accounting/accounting_test.go) · [Annual worksheet and payments ZIP](../../../../../tests/feature/german_accounting_test.go) · [2027 worksheet without form lines](../../../../../tests/feature/german_year_change_test.go)
