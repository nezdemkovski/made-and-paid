# TAX-35 · Control statement detail threshold

[Register](../../../README.md) · [Czechia / vat](../../../tax.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Choose itemized or grouped reporting using gross document value.

## Legal basis

**Scope** 2026

[Czech VAT Act 235/2004 Sb.](https://www.zakonyprolidi.cz/cs/2004-235) · For ordinary domestic transactions with valid DIČ and no special corrections, [§ 101c](https://www.zakonyprolidi.cz/cs/2004-235#p101c), [DPHKH1, A.4–5 and B.2–3](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHKH1) and [Financial Administration FAQ, III, question 6](https://financnisprava.gov.cz/cs/dane/dane/dan-z-pridane-hodnoty/kontrolni-hlaseni-dph/caste-dotazy-a-odpovedi) agree with the [absolute gross threshold](../../../../../support/tax/countries/cz/vat/control_statement.go#L80). Exactly 10,000 including VAT stays in A.5/B.3. At 10,000.01 it moves to A.4/B.2. The threshold uses the full document before proportional deduction. Check special bad-debt corrections separately.

## Current implementation

[ComputeControlStatement](../../../../../support/tax/countries/cz/vat/control_statement.go#L46)

## Formula and rounding

For ordinary nonempty bands, itemize domestic documents with digits in the VAT ID and absolute gross strictly above 10,000 in A4/B2. Aggregate other sales in A5 and other domestic purchases in B3. Apply the deductible share to purchase amounts after testing the full gross.

## Expected calculation and worked example

An ordinary domestic purchase with supplier VAT ID and gross 12,100 enters B2 even with only 50% deductible.

## Edge cases

Check positive and negative gross values of exactly 10,000.

## Tests

[Scenario review](../../../vat-audit.md#register-coverage) · 24 December 2026

Direct coverage in [the B2 and B3 boundary](../../../../../support/tax/countries/cz/vat/proportional_test.go#L68).

Related scenarios: [test](../../../../../support/tax/countries/cz/vat/control_statement_test.go#L31).
