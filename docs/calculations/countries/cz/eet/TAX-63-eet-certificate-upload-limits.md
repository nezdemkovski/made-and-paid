# TAX-63 · EET certificate upload limits

[Register](../../../README.md) · [Czechia / eet](../../../tax.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Bound credential input before opening a certificate.

## Legal basis

**Scope** EET 2.0, published for 2027

The [CA EET renewal process, version 2](https://eet.gov.cz/assets/cs/cmsmedia/pro-vyvojare/CAEET_postupy_zadost_certifikat_v2.pdf#page=5) describes certificate use and renewal. The upload size, password length and accepted filename extensions below are local form limits, separate from certificate validity.

## Current implementation

[eet.go](../../../../../actions/eet.go#L69) · [eet.go](../../../../../actions/eet.go#L241)

## Formula and rounding

Accept p12 and pfx files with a maximum size setting of 64 kilobytes and passwords up to 255 characters. The [reader](../../../../../actions/eet.go#L241) independently limits the bytes read to 64 × 1,024. Omitting the file requires existing credentials.

## Expected calculation and worked example

The reader returns at most 65,536 bytes from a 65,537-byte stream. This limit alone does not establish that the credential is valid.

## Edge cases

Check the size validator before the reader and confirm an omitted file on initial setup produces the certificate-required error.

## Tests

See [eet_test.go](../../../../../tests/feature/eet_test.go#L151) for related scenarios. The worked example and edge case are independent checks.
