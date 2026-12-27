# DE-40 · International references and legacy CSV overlap

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 27 December 2026

## Purpose

Keep payment references distinct during import and pairing. This shared workflow uses the issuer profile, independently of payee, account currency or UI language.

## Legal basis

The matching policy is a product decision. The bank reference alone cannot establish entitlement to payment.

## Current implementation

[Pairing and import](../../../../../actions/bank_pairing.go) · [Normalization](../../../../../support/statements/statements.go) · [CSV identity](../../../../../support/statements/csv.go) · [Profile](../../../../../support/tax/country/profile.go)

## Formula and rounding

For Czech electronic statements, the whole reference must satisfy the issuer’s numeric pattern and length limit before matching. Strip leading zeros only after validation. The mapped CSV reference column retains its existing digit extraction. Germany and other unrestricted profiles ignore case and whitespace and retain punctuation, prefixes and leading zeros. CSV fingerprints use the normalized value. Automatic matching and candidate ranking compare the same reference. Require a unique eligible amount under [BANK-08](../../../shared/banking/BANK-08-unique-automatic-payment-pairing.md).

## Expected calculation and worked example

RF18 5390 0754 7034 matches rf18539007547034. The invoice reference 18539007547034 remains distinct. A Czech CSV reference of 2024/07 still matches 202407. A CAMT message of “Invoices 12 and 34” stays available for manual review. Only the numeric reference 001234 in this example matches 1234.

## Edge cases

Legacy CSV fingerprints lack the original prefix. For each international CSV row without a bank ID, check whether the first occurrence of its historical numeric fingerprint exists in the account. A mapped bank ID must identify a single booking with consistent details on replay. Any historical fingerprint overlap rejects the entire file before insertion, independent of row order. Compare against the ledger and submit only new rows with stable bank IDs. An old INV-0012 and a new ORDER-12 with otherwise identical fields require this review.

Missing references, multiple eligible matches and unmatched partial amounts require review. Previously imported references stripped to digits cannot be reconstructed. International CSV rows without bank IDs receive a separate full-reference fingerprint.

## Tests

[International statement scenarios](../../../../../tests/feature/bank_international_test.go) · [Ambiguity and manual review](../../../../../tests/feature/bank_pairing_test.go)
