# SUP-11 · Payment code priority

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Use the issuer’s accepted payment format before a shared fallback.

## Legal basis

**Scope** Exchange standards for Czech issuers, December 2026

[EPC069-12 v3.0](https://www.europeanpaymentscouncil.eu/sites/default/files/kb/file/2022-09/EPC069-12%20v3.0%20Quick%20Response%20Code%20-%20Guidelines%20to%20Enable%20the%20Data%20Capture%20for%20the%20Initiation%20of%20an%20SCT_0.pdf#page=3) permits 70 beneficiary characters, 140 unstructured remittance characters and 331 bytes overall. The encoder counts Unicode characters for each field and bytes for the complete payload. It accepted 331 bytes and rejected 332 with both text fields still within their limits.

The [QR Platba specification, tables 1 and 3](https://qr-platba.cz/pro-vyvojare/specifikace-formatu/) allows an uppercase ISO 4217 currency in CC. The common domestic processing profile covers CZK only. For the same valid Czech IBAN and EUR 4, the registry selected SPAYD with CC:EUR for a Czech issuer and EPC for a German issuer. Priority is an application decision. The EUR format is syntactically permitted and does not guarantee acceptance by every Czech bank.

## Current implementation

[registry.go](../../../../support/tax/country/registry.go#L144), [tax.go](../../../../support/tax/tax.go#L10), [epc.go](../../../../support/tax/epc/epc.go#L37)

## Formula and rounding

Try issuer-specific payment formats before the shared EPC encoder. Use the first successful result. EPC caps recipient and remittance at 70 and 140 characters, then rejects payloads above 331 bytes. Czech SPAYD can handle EUR before EPC.

## Expected calculation and worked example

An eligible Czech EUR 4 payment with account 2001234567/2010 uses SPAYD with amount 4.00.

## Edge cases

Check an EPC payload over 331 bytes even when each text field meets its character limit.

## Tests

[Scenario review](../../combination-audit.md#currency-invoice-classification-and-payment-codes) · 24 December 2026

Ran the [registry priority cases](../../../../support/tax/country/registry_test.go#L216), [EUR SPAYD case](../../../../support/tax/countries/cz/spayd/spayd_test.go#L50) and [EPC cases](../../../../support/tax/epc/epc_test.go#L11). For the byte boundary, used 70 Ž characters as the name and a 140-character message with two then three Ž characters, filling the rest with X, a German IBAN and EUR 4.
