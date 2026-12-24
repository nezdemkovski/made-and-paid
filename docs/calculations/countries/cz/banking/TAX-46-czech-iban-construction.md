# TAX-46 · Czech IBAN construction

[Register](../../../README.md) · [Czechia / banking](../../../tax.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Build an international account identifier from a domestic bank number.

## Legal basis

**Scope** December 2026 review

[ČNB Decree 169/2011 Sb. §§ 4–6](https://e-sbirka.gov.cz/sb/2011/169) and [EBS 204, p. 13](https://www.cnb.cz/export/sites/cnb/cs/platebni-styk/.galleries/iban/download/EBS204.pdf#page=13), Czech IBAN generation in 2026.

[IBAN](../../../../../support/tax/countries/cz/spayd/spayd.go#L32) uses four bank digits, six prefix digits and ten account digits. Check digits equal 98 − ((BBAN followed by 123500) mod 97). [19-2000145399/0800 gives CZ6508000000192000145399](../../../../../support/tax/countries/cz/spayd/spayd_test.go#L10). Generation alone does not validate the underlying account.

## Current implementation

[IBAN](../../../../../support/tax/countries/cz/spayd/spayd.go#L32)

## Formula and rounding

Build the BBAN from the bank code, six-digit prefix and ten-digit account padded with leading zeros. CZ check digits = 98 − remainder of BBAN with 123500 appended modulo 97.

## Expected calculation and worked example

The number 19-2000145399/0800 gives CZ6508000000192000145399.

## Edge cases

Check an input without a bank code.

## Tests

[Scenario review](../../../combination-audit.md#currency-invoice-classification-and-payment-codes) · 24 December 2026

Related scenarios: [test](../../../../../support/tax/countries/cz/spayd/spayd_test.go#L10), [19-2000145399/0800 gives CZ6508000000192000145399](../../../../../support/tax/countries/cz/spayd/spayd_test.go#L10).
