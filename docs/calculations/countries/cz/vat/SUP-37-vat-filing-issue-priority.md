# SUP-37 · VAT filing issue priority

[Register](../../../README.md) · [Czechia / vat](../../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Identify the first blocking problem and any applicable warnings.

## Legal basis

**Review on 23 December 2026** · Under [VAT Act § 73](https://www.zakonyprolidi.cz/cs/2004-235#p73)(5), incomplete evidence may require a separate assessment. Returning the missing-ID warning before inspecting rates is an application decision. Clearing that warning can expose an unknown rate on the same document. See [filing exclusions](TAX-27-vat-filing-exclusions.md).

## Current implementation

[issues.go](../../../../../support/tax/countries/cz/vat/issues.go)

## Formula and rounding

Missing domestic supplier VAT ID takes precedence. Check rates only for ordinary issued documents, reverse-charge purchases and domestic purchases. Unknown rates stop the check. Historical rates may coexist with a warning about a nonzero sum of nonpositive-rate bases. Issued EU reverse charges can instead report a missing supply code. They skip rate checks, so that warning cannot coexist with a historical-rate warning.

An issued invoice with different zero-rate treatments gets a specific warning before the generic unclassified-supply checks. A credit with a known EU supply code triggers a count and offset review. Both appear in the period issues. Access to the underlying document is checked separately. See [the return guard](TAX-29-ordinary-vat-sales.md) and [recapitulative statement](TAX-37-eu-recapitulative-statement.md).

## Expected calculation and worked example

A domestic purchase missing the supplier VAT ID and carrying an unknown rate reports the missing VAT ID first.

## Edge cases

Check that a historical rate warning alone does not omit the document.

## Tests

[Conflicting treatments and offsetting EU credits](../../../../../support/tax/countries/cz/vat/eligibility_test.go) · [Rejected exports](../../../../../tests/feature/vat_classification_test.go#L138)

Related scenarios: [test](../../../../../support/tax/countries/cz/vat/issues_test.go#L9).
