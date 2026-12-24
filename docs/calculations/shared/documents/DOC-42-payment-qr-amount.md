# DOC-42 · Payment QR amount

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Carry a positive outstanding balance into a supported payment code.

## Legal basis

**Scope** Exchange standard, December 2026

[EPC069-12 v3.0, AT-04](https://www.europeanpaymentscouncil.eu/sites/default/files/kb/file/2022-09/EPC069-12%20v3.0%20Quick%20Response%20Code%20-%20Guidelines%20to%20Enable%20the%20Data%20Capture%20for%20the%20Initiation%20of%20an%20SCT_0.pdf#page=3) and [Encode](../../../../support/tax/epc/epc.go#L37) accept EUR 0.01 through 999,999,999.99 inclusive. This does not certify the other QR fields.

## Current implementation

[Rendering the encoded matrix](../services/SUP-61-qr-module-runs.md) follows payment amount selection.

[InvoicePaymentCode](../../../../support/documents/qr.go#L18), [Encode](../../../../support/tax/epc/epc.go#L37)

## Formula and rounding

Payment QR uses a positive remaining balance for a visible bank transfer. EPC accepts EUR rounded to cents between 0.01 and 999,999,999.99. IBAN validation moves the first four characters to the end, converts letters to 10…35 and requires remainder 1 modulo 97. The encoder also checks the IBAN format, requires a nonempty normalized beneficiary name, limits the name to 70 code points and the remittance text to 140, and rejects codes exceeding 331 bytes.

## Expected calculation and worked example

An eligible EUR bank transfer with 120 billed and 20 paid encodes EUR 100.00 in the EPC amount field.

## Edge cases

Check that a fully paid invoice produces no payment QR.

## Tests

[Scenario review](../../combination-audit.md#currency-invoice-classification-and-payment-codes) · 24 December 2026

[TestEncode](../../../../support/tax/epc/epc_test.go#L11) checks both amount endpoints, invalid amounts, a malformed IBAN, an empty beneficiary, truncation and the UTF-8 byte limit.
