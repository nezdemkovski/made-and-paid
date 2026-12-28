# DE-51 · EÜR cash timing

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Partial

**Last verified** 24 December 2026 for the ordinary payment-date rule

**Code reviewed** 28 December 2026

## Purpose

Prepare an annual cash worksheet for manual review and entry in ELSTER.

## Legal basis

[EStG § 4(3)](https://www.gesetze-im-internet.de/estg/__4.html) defines the income surplus calculation. [EStG § 11](https://www.gesetze-im-internet.de/estg/__11.html) covers receipt and payment timing including exceptions for recurring items. Review the [BMF instructions](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Steuerarten/Einkommensteuer/2026-09-01-anlage-EUER-2026.pdf?__blob=publicationFile&v=3) for the applicable year. The acts in [BGBl. 2026 I Nr. 408](https://www.recht.bund.de/eli/bund/bgbl-1/2026/408) and [Nr. 412](https://www.recht.bund.de/eli/bund/bgbl-1/2026/412) change neither § 4(3) nor § 11 EStG from 1 January 2027, so the cash timing also applies to 2027.

## Current implementation

[Payment window and source file](../../../../../actions/german_accounting_eur.go) · [Cash split and worksheet](../../../../../support/tax/countries/de/accounting/eur.go) · [Cumulative proportional allocation](../../../../../support/tax/decimal/proportion.go)

## Formula and rounding

For each German company's EUR document, order payments by payment date and ID. Include previous years in the cumulative amount, then select payments dated within the calendar year. Exclude unpaid amounts, drafts, cancelled invoices, deleted records and non-deductible expenses. Each payment's VAT is the difference of two allocations of document VAT in proportion to cumulative gross before and after the payment. Round each allocation to cents half away from zero. The remaining paid amount goes to the [base field](DE-52-eur-fields.md). Signed receipts minus signed eligible payments yield a provisional surplus.

## Expected calculation and worked example

A EUR 0.06 invoice includes EUR 0.01 VAT. Two EUR 0.03 receipts on consecutive sides of New Year carry EUR 0.01 then EUR 0.00 VAT. Rounding each independent proportion would double the tax.

## Edge cases

Before allocating VAT, require a nonzero document total. Both cumulative payments before and after each payment must lie between zero and the signed document total, including the endpoints. This also covers negative corrections. A EUR 119 invoice paid EUR 60 in December and EUR 59 in January allocates EUR 9.42 of its EUR 19 VAT to January. EUR 59.01 in January instead stops the whole download and identifies the invoice for review. Excess cash requires separate reconciliation.

The payment ledger and worksheet use the same split.

Rows dated 22–31 December and 1–10 January are flagged. Review both adjacent years, due dates, recurrence and economic attribution manually. The worksheet leaves payment dates unchanged. Resolve long-term prepayments and any adjustments outside the worksheet. Unsupported currencies, advance settlements, mixed zero and taxable sales and special deductions require separate review. An empty period gives no conclusion about filing obligations.

## Tests

[Accounting boundaries](../../../../../support/tax/countries/de/accounting/exports_test.go)

[Partial receipts across years](../../../../../support/tax/countries/de/accounting/accounting_test.go) · [Paid, unpaid and next-year payments](../../../../../tests/feature/german_accounting_test.go)
