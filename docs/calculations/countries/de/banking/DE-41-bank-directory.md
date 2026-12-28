# DE-41 · German IBAN bank lookup

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 28 December 2026

## Purpose

Suggest the issuing bank and BIC on bank account and contact forms.

## Legal basis

Use the [Bundesbank bank sort codes](https://www.bundesbank.de/en/tasks/payment-systems/services/bank-sort-codes/download-bank-sort-codes-626218). The [source CSV](https://www.bundesbank.de/resource/blob/926192/f59abcdcf30c13019223134473b74fe8/472B63F073F071307366337C94F8C870/blz-aktuell-csv-data.csv) covers 7 December 2026 to 7 March 2027.

## Current implementation

[Directory](../../../../../support/tax/countries/de/banks.go) · [Data](../../../../../support/tax/countries/de/banks.tsv) · [Profile](../../../../../support/tax/country/profile.go) · [Suggestion](../../../../../resources/js/features/bank-lookup/components/bank-suggestion.tsx) · [Accounts](../../../../../resources/js/pages/BankAccounts/Index.tsx) · [Contacts](../../../../../resources/js/features/subjects/components/subject-form.tsx)

## Formula and rounding

The snapshot has no end date in the application, because the user confirms each suggestion and can correct it. Follow the [German IBAN structure](https://www.bundesbank.de/en/tasks/payment-systems/services/iban-rules/iban-rules-626476). Remove whitespace, uppercase and require DE followed by twenty digits with a valid GOBL IBAN checksum. Positions 5–12 give the BLZ. Use the record with attribute 1, BIC present and change code other than D. Show a suggestion for explicit confirmation. Preserve an existing account label.

## Expected calculation and worked example

DE89 3704 0044 0532 0130 00 gives BLZ 37040044, Commerzbank and COBADEFFXXX.

## Edge cases

Invalid or unknown IBANs leave manual entry available. The lookup cannot verify account ownership. After the source period a new, closed or renamed bank can be missing or outdated until the snapshot is updated. For each [quarterly release](https://www.bundesbank.de/en/tasks/payment-systems/services/bank-sort-codes), compare the new CSV with the snapshot. Review the primary records, deleted codes and BICs. Update the TSV and the source link together.

## Tests

[Checksums and unknown banks](../../../../../support/tax/countries/de/de_test.go) · [Company and contact forms](../../../../../tests/feature/banking_test.go)
