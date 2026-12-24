# DOC-20 · Due and expiry dates

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Determine when an invoice is due or an offer expires.

## Legal basis

**Scope** Czech transactions, December 2026

[Civil Code § 1963](https://www.zakonyprolidi.cz/cs/2012-89#p1963) provides a default 30-day B2B term with triggers including invoice receipt, supply or agreed acceptance. If goods arrive on 1 December and the invoice arrives on 3 December, a term counted from issue on 1 December can start early. [§ 607](https://www.zakonyprolidi.cz/cs/2012-89#p607) also affects periods ending on non-working days. The editor proposes dates based on configured terms. Check the contract, delivery dates and applicable period rules separately. The estimate’s one-month validity is a preset.

## Current implementation

[buildInvoice](../../../../actions/invoice_build.go#L99), [BuildEstimate](../../../../actions/estimates.go#L154)

## Formula and rounding

Invoice due date = issue date + days from form, stored record or settings. An explicit due date wins. New estimates default to one month from issue. An update that omits expiry preserves the stored date even if the issue date changes.

## Expected calculation and worked example

A 1 December 2026 issue date and 14-day terms give 15 December 2026. A new estimate defaults to 1 January 2027.

## Edge cases

Check that an explicit due date overrides the calculated date.

## Tests

[New estimate](../../../../tests/feature/estimates_test.go#L75) checks the initial month. [Expiry on update](../../../../tests/feature/api_document_changes_test.go#L60) preserves an omitted date and rejects an explicit blank.
