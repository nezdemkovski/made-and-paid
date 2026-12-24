# TAX-23 · VAT filing document selection

[Register](../../../README.md) · [Czechia / vat](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Select the source documents and tax rows assigned to a filing period.

## Legal basis

**Scope** 2026

[VAT Act §§ 20a and 73(1)–(2)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p73) and the [Financial Administration update on late receipt](https://financnisprava.gov.cz/cs/financni-sprava/novinky/novinky-2026/aktualizace-sdeleni-financni-spravy-cr-z-13042026) distinguish the supplier’s tax point from the first period when the recipient holds the document. For ordinary input VAT charged by another payer, receipt after month end cannot be backdated merely because the return is still pending.

On 24 December 2026 the linked Financial Administration notice confirmed the receipt rule following the Court of Justice decision of 26 November in C-167/26 RX. The tested period selector uses the first permissible period for an ordinary positive domestic deduction with the receipt date supplied. The invoice date fallback is an assumption that requires confirmation from the records.

## Current implementation

[vatDocuments](../../../../../actions/vat_statements.go#L212) · [Period slices](../../../../../actions/vat_statements.go#L437) · [Control statement](../../../../../support/tax/countries/cz/vat/control_statement.go#L46)

## Formula and rounding

Use the taxable supply date or issue date as the tax point. Include live invoices, corrections and tax documents excluding cancellations. Prefer VAT rows after advances. Include expenses for VAT payers or reverse charge. For ordinary positive domestic input VAT, use the later of the tax point and received date for filing. Preserve the tax point in KH and rate lookups. Reverse charge keeps the original period for the return. For the EU statement, [TAX-37](TAX-37-eu-recapitulative-statement.md) applies a separate buyer notification date to qualifying goods adjustments.

## Expected calculation and worked example

A CZK 10,000 purchase taxed at 21% on 31 January, received on 2 February, first contributes CZK 2,100 to the February deduction. The February B.2 entry keeps 31 January as DPPD. A December purchase received in February crosses the year boundary the same way.

## Edge cases

Receipt defaults to issue date when omitted. Verify actual possession, eligibility, time limits, negative corrections, special tax points and advance settlements separately. The date alone cannot establish entitlement.

## Tests

[PostgreSQL and XML](../../../../../tests/feature/vat_classification_test.go#L9) · [Filing audit](../../../vat-audit.md#register-coverage)
