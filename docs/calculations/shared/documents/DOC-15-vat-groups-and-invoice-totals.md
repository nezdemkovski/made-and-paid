# DOC-15 · VAT groups and invoice totals

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `ab0f90b` and the gross VAT correction · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Reconcile tax groups with the document total and amount due.

## Legal basis

**Scope** Czech transactions, December 2026

[VAT Act § 37](https://www.zakonyprolidi.cz/cs/2004-235#p37) and [§ 47](https://www.zakonyprolidi.cz/cs/2004-235#p47) establish tax on the applicable bases. The [Peppol category calculation](https://docs.peppol.eu/poacc/billing/3.0/rules/ubl-tc434/BR-CO-17/), [VAT summation](https://docs.peppol.eu/poacc/billing/3.0/rules/ubl-tc434/BR-CO-14/), [inclusive total](https://docs.peppol.eu/poacc/billing/3.0/rules/ubl-tc434/BR-CO-15/) and [amount due](https://docs.peppol.eu/poacc/billing/3.0/rules/ubl-tc434/BR-CO-16/) provide independent checks on the two-decimal group and document arithmetic. The grouping convention is a technical choice. Czech law supplies the rates and basis.

At 21%, 66.66 × 0.21 rounds to 14.00. Another 100 at 12% contributes 12.00, yielding 26.00 tax and 192.66 gross. Two 0.02 net lines at 21% yield 0.01 together. In a separate payment case the gross 1,210.48 plus −0.48 rounding gives a stored total of 1,210.00. Deposits and payments of 250 then give 960.00 due. The unadjusted inclusive amount stays 1,210.48 in UBL.

The [2026 wording of § 37(b)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p37) and [Financial Administration guidance on gross pricing](https://financnisprava.gov.cz/cs/financni-sprava/novinky/novinky-2019/vypocet-dph-a-zaokrouhlovani-od-1-10-2019) define VAT as a difference. At the 12% half-haler boundary, the exact difference is 0.015 for 0.14 gross. Rounding this tax once and retaining gross as entered is the product convention. The sources do not prescribe a tie breaker.

## Current implementation

[toGobl](../../../../support/documents/gobl.go#L254), [CalculateOwned](../../../../support/tax/documents/documents.go#L94), [totalsOf](../../../../support/documents/totals.go#L47)

## Formula and rounding

GOBL groups bases and tax by rate using RoundingRuleCurrency. For VAT-inclusive invoices [PrepareOwned](../../../../support/tax/documents/documents.go#L54) defaults an omitted rule to currency rounding, matching the invoice builder. GOBL rounds the tax on the combined gross per rate, then derives the group base by subtraction. The [line allocation](../../../../support/tax/documents/lines.go) follows the change in cumulative VAT within each group. GOBL invoice totals remain authoritative. For a single CZK 0.14 gross line at 12%, both paths give 0.12 base and 0.02 VAT under the [line rounding convention](DOC-14-tax-inclusive-line-bases.md#edge-cases). Group total = base + tax. Application Subtotal maps to GOBL Total, VatTotal to Tax, Total to Payable and Payable to Due if present, otherwise Payable.

## Expected calculation and worked example

Two 33.33 lines at 21% and one 100.00 line at 12% yield 166.66 net, 26.00 tax and 192.66 total.

## Edge cases

Check that advances reduce the amount due without reducing the billed total.

## Tests

[Signed VAT ties and adjacent amounts](../../../../support/tax/documents/lines_test.go#L36) · [Invoice and ISDOC reconciliation](../../../../support/documents/czech_vat_regression_test.go#L227)

[Scenario review](../../document-audit.md) · 24 December 2026

See [local GST at the same percentage as VAT](../../../../support/documents/totals_test.go#L66).

See [GST without VAT groups](../../../../support/tax/documents/documents_test.go#L253).

Ran [VAT by rate](../../../../support/tax/documents/documents_test.go#L58) and [rounding after advances](../../../../support/tax/documents/documents_test.go#L94). Direct calculation and XML probes reproduced the amounts above.
