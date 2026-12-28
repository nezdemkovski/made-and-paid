# DE-41 · German IBAN bank lookup and directory updates

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 28 December 2026

## Purpose

Suggest the issuing bank and BIC on bank account and contact forms.

## Legal basis

Use the [Bundesbank bank sort codes](https://www.bundesbank.de/de/aufgaben/unbarer-zahlungsverkehr/serviceangebot/bankleitzahlen/download-bankleitzahlen-602592). The first line of the [data](../../../../../support/tax/countries/de/banks.tsv) records the validity period printed next to the CSV on that page and the CSV address. The bundled file is valid from 7 December 2026 through 7 March 2027. The page expects the next file, valid from 8 March 2027, in February 2027.

## Current implementation

[Directory](../../../../../support/tax/countries/de/banks.go) · [Data](../../../../../support/tax/countries/de/banks.tsv) · [Import and checks](../../../../../scripts/germandata/banks.go) · [Download limits](../../../../../scripts/germandata/main.go) · [Scheduled pull request](../../../../../.github/workflows/german-reference-data.yml) · [Profile](../../../../../support/tax/country/profile.go) · [Suggestion](../../../../../resources/js/features/bank-lookup/components/bank-suggestion.tsx) · [Accounts](../../../../../resources/js/pages/BankAccounts/Index.tsx) · [Contacts](../../../../../resources/js/features/subjects/components/subject-form.tsx)

## Formula and rounding

Use the company date to check the inclusive directory dates from the data file. Follow the [German IBAN structure](https://www.bundesbank.de/en/tasks/payment-systems/services/iban-rules/iban-rules-626476). Remove whitespace, uppercase and require DE followed by twenty digits with a valid GOBL IBAN checksum. Positions 5–12 give the BLZ. Use the record with attribute 1, BIC present and change code other than D. Show a suggestion for explicit confirmation. Preserve an existing account label.

## Expected calculation and worked example

DE89 3704 0044 0532 0130 00 gives BLZ 37040044, Commerzbank and COBADEFFXXX.

## Edge cases

Invalid or unknown IBANs leave manual entry available. The lookup cannot verify account ownership. Outside the validity period, enter details manually. A daily workflow reads the download page and picks the one directory valid on that day. It rebuilds the TSV from the CSV and stops when the columns change, a row is malformed or the file has fewer than 2,000 banks. A changed CSV for the bundled period also stops it. A directory with a new period replaces the bundled one in one pull request for review. The workflow needs the [setup step in DE-36](../vat/DE-36-monthly-quote-publications.md#formula-and-rounding) to open it. Review deleted codes and changed BICs in the diff. Between the start of a new period and the merge, the old file has expired and the form offers no suggestion.

## Tests

[Checksums and unknown banks](../../../../../support/tax/countries/de/de_test.go) · [Validity header](../../../../../support/tax/countries/de/banks_test.go) · [Official page and CSV samples, layout changes and replays](../../../../../scripts/germandata/banks_test.go) · [Company and contact forms](../../../../../tests/feature/banking_test.go)
