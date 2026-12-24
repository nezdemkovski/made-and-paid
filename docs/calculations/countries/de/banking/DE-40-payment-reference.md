# DE-40 · International payment references

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Keep payment references distinct during import and pairing. This shared workflow uses the issuer profile, independently of payee, account currency or UI language.

## Legal basis

The matching policy is a product decision. The bank reference alone cannot establish entitlement to payment.

## Current implementation

[Pairing and import](../../../../../actions/bank_pairing.go) · [Normalization](../../../../../support/statements/statements.go) · [CSV identity](../../../../../support/statements/csv.go) · [Profile](../../../../../support/tax/country/profile.go)

## Formula and rounding

The Czech numeric profile keeps digits and removes leading zeros. Germany and other unrestricted profiles ignore case and whitespace and retain punctuation, prefixes and leading zeros. CSV fingerprints use the normalized value. Automatic matching and candidate ranking compare the same reference. Require a unique eligible amount under [BANK-08](../../../shared/banking/BANK-08-unique-automatic-payment-pairing.md).

## Expected calculation and worked example

RF18 5390 0754 7034 matches rf18539007547034. The invoice reference 18539007547034 remains distinct. Czech 2024/07 still matches 202407.

## Edge cases

Missing references, multiple eligible matches and unmatched partial amounts require review. Previously imported references stripped to digits cannot be reconstructed. Review historical overlaps before importing old CSVs without bank IDs because their fingerprints can change.

## Tests

[International statement scenarios](../../../../../tests/feature/bank_international_test.go) · [Ambiguity and manual review](../../../../../tests/feature/bank_pairing_test.go)
