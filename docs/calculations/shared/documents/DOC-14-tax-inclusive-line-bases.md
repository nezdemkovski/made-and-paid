# DOC-14 · Tax-inclusive line bases

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `ab0f90b` and the gross VAT correction · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Recover net amounts from the full gross line.

## Legal basis

**Scope** Czech transactions, December 2026

For ordinary Czech gross prices without a payment adjustment, [VAT Act § 37(b)](https://www.zakonyprolidi.cz/cs/2004-235#p37) subtracts gross divided by 1.21 or 1.12 from gross to obtain VAT. The quotient is the net base. CZK 350 / 1.21 gives 289.256… or 289.26 at two places, leaving 60.74 tax. CZK 112 / 1.12 gives 100. This check covers single-line base recovery. The unit display precision and reconciliation of individually rounded lines are separate.

The [2026 wording of § 37(b)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p37) and [Financial Administration guidance on gross pricing](https://financnisprava.gov.cz/cs/financni-sprava/novinky/novinky-2019/vypocet-dph-a-zaokrouhlovani-od-1-10-2019) define VAT as a difference. At the 12% half-haler boundary, the exact difference is 0.015 for 0.14 gross. Rounding this tax once and retaining gross as entered is the product convention. The sources do not prescribe a tie breaker.

## Current implementation

[NetLines](../../../../support/tax/documents/lines.go#L20)

## Formula and rounding

For tax-inclusive prices accumulate the rounded gross by GOBL rate group in invoice order. [GOBL Percentage.From](https://github.com/invopop/gobl/blob/v0.513.0/num/percentage.go) extracts VAT on the running gross. [IncludedVAT](../../../../support/tax/decimal/decimal.go) keeps the same four guard digits as [GOBL currency rounding](https://github.com/invopop/gobl/blob/v0.513.0/tax/totals_calculator_currency.go). Each line takes the change in rounded VAT. Subtract that increment from the line gross to display its base. Net price comes from a GOBL copy with included taxes removed. At 1,000 × 0.35 and 21%, base is 289.26 and net price is 0.2893.

R rounds to the result currency’s precision. R₀ rounds to a whole unit.

## Expected calculation and worked example

1,000 units at 0.35 gross and 21% VAT give 350.00 gross, 289.26 base and 0.2893 net unit price.

Two 0.14 gross lines at 12% yield 0.03 VAT on 0.28. The first takes 0.02 and the second 0.01, giving bases of 0.12 and 0.13. Interleaving another rate leaves this allocation unchanged.

## Edge cases

At 12%, CZK 0.14 − 0.14 / 1.12 gives exactly 0.015 tax. We round VAT half away from zero to 0.02 and use the residual 0.12 as the displayed base. A refund reverses both signs. Rounding the intermediate quotient separately would produce 0.13 net and overstate the gross by 0.01 when combined with rounded VAT.

## Tests

[API matrix and stored half-heller line, rate and payable](../../../../tests/feature/api_invoice_matrix_test.go)

[Signed VAT ties and adjacent amounts](../../../../support/tax/documents/lines_test.go#L36) · [Invoice and ISDOC reconciliation](../../../../support/documents/czech_vat_regression_test.go#L227)

[Scenario review](../../document-audit.md) · 24 December 2026

See [invalid invoice data during gross line copying](../../../../support/tax/documents/lines_test.go#L97).

Related scenarios: [test](../../../../support/tax/documents/lines_test.go#L25).
