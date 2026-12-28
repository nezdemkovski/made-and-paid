# TAX-34 · VAT payable or refundable

[Register](../../../README.md) · [Czechia / vat](../../../tax.md)

**Verification status** Verified

**Last verified** 28 December 2026 for the covered cases

**Code reviewed** 24 December 2026 · [VAT audit](../../../vat-audit.md#register-coverage)

## Purpose

Determine VAT payable or the excess deduction after eligible traveller refunds.

## Legal basis

**Scope** Czech regular VAT returns for 2026 and 2027, using supported documents and additional whole-crown figures taken from the payer’s records. Supplements for other years are refused.

[VAT Act § 84(10)–(12)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p84) distinguishes the traveller's application deadline from the payer's claim. For an eligible [§ 66(3)–(4) export](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p66), the earliest claim period is the period in which the payer both holds customs confirmation of exit from the EU and has paid the traveller. The claim expires at the end of the calendar year following the year of exit confirmation. Check the original receipt, eligibility, proof, payment and applicable deadlines before entering the claim.

The [Financial Administration DPHDP3 instructions, Věta 6](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3) assign the actual refund to line 61 (`dan_vrac`). Line 62 totals output VAT on lines 1–13, subtracts 61 and adds applicable tax under § 108(4)(g)–(h). Line 63 combines eligible deductions, including adjustments. Lines 64 and 65 show the two possible signs of the balance.

[Official instructions for lines 53 and 63](https://financnisprava.gov.cz/assets/tiskopisy/5412_22.pdf#page=4) and [VAT Act § 76(7)–(10)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p76) require the current period in the annual total and the signed change on line 53. Line 63 also includes any separate § 78 adjustment on line 60.

For 2027 the [VAT Act as effective from 1 January 2027](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20270101) keeps §§ 19c, 23, 24, 25, 75, 76, 77, 78 to 78e, 79 to 79e, 84 and 108 for the lines below. [Act 180/2026 Sb., part three](https://www.zakonyprolidi.cz/cs/2026-180) repeals the passenger car cap in § 72(3), (4) and (10) and § 77a. Its § 33 keeps the earlier wording for cars acquired before 2027. [Act 215/2026 Sb.](https://www.zakonyprolidi.cz/cs/2026-215) changes only § 55a. The [DPHDP3 structure 03.01.04 of 11 August 2026](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3) and its XSD are unchanged. The [instructions for 2027](https://financnisprava.gov.cz/assets/tiskopisy/5412_23.pdf#page=3) only mark the car cap on lines 43–44 and § 77a on line 45 as the wording effective until 31 December 2026. Lines 7–9, 42–45, 60 and 61–66 keep their meaning.

## Current implementation

[Monthly claim form](../../../../../resources/js/features/vat-filings/components/traveller-refunds.tsx#L12) · [Save the claim](../../../../../actions/vat_traveller_refunds.go#L25) · [Month or quarter](../../../../../actions/vat_traveller_refunds.go#L65) · [Return inputs](../../../../../support/tax/countries/cz/vat/return.go#L45) · [Summary](../../../../../support/tax/countries/cz/vat/return_totals.go#L61) · [XML](../../../../../support/tax/countries/cz/vat/epo_forms.go#L92) · [Workbook](../../../../../support/tax/countries/cz/overview.go#L147) · [MCP summary](../../../../../actions/mcp_reports_tax.go#L107) · [2026_12_24_000008_vat_traveller_refunds.go](../../../../../database/migrations/2026_12_24_000008_vat_traveller_refunds.go) · [vat.go](../../../../../support/tax/countries/cz/vat/vat.go)

The [supplement form](../../../../../resources/js/features/vat-filings/components/vat-supplement.tsx) takes missing whole-crown figures for exactly one return in a [verified year](../../../../../support/tax/countries/cz/vat/supplement_years.go). [Save](../../../../../actions/vat_supplement.go) replaces the [account, year and period entry](../../../../../database/migrations/2026_12_24_000021_vat_supplements.go). The [route](../../../../../routes/reports.go) requires write access and Czech VAT filings. The [period adapter](../../../../../actions/vat_settlement.go) supplies these totals to the summary, [XML](../../../../../support/tax/countries/cz/vat/epo_forms.go) and [workbook](../../../../../support/tax/countries/cz/overview.go).

Use [DPHDP3](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3) fields for standard and reduced imports on lines 7–8, new means of transport on 9, customs-administered claims on 42, additional full claims on 43–44, corrections on 45 and the [§ 78](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p78) adjustment on 60. Do not repeat amounts already posted by the document ledger. The § 108 addition feeds line 62 only. Output of 210 + 60 + 420 + 20 gives 710. Claims of 105 + 630 + 60 − 11 give 784 on line 46. A −30 adjustment leaves 754 on line 63 and 44 refundable.

## Formula and rounding

A regular payer enters an eligible month’s total in CZK to at most two decimal places. A second save replaces the same company, year and month. Zero clears the amount. Future months and identified-person filings cannot record a claim. Quarterly returns sum three exact monthly amounts before whole-crown rounding, half away from zero.

Line 62 = rounded output lines 1–13 minus rounded line 61 plus the separately supplied § 108(4)(g)–(h) tax. Line 63 = full deductions on line 46 (lines 40–45) plus line 52, signed annual settlement on line 53 and signed adjustment on line 60. For result = 62 − 63, line 64 = max(result, 0) and line 65 = max(−result, 0). Zero-valued XML attributes are omitted. The refund changes the VAT return independently of invoice settlements, sales, control statements and bank balances.

## Expected calculation and worked example

The [year-end settlement test](../../../../../tests/feature/vat_settlement_test.go) keeps a November expense at its provisional 60% coefficient. On input VAT of 210, November deducts 126. With a 75% annual coefficient the final entitlement is 158 after rounding up. The December monthly return adds only 32. The alternative quarterly view does not apply the monthly settlement.

Output of 2,100 and a documented refund of 420 with no deductions give 1,680 on lines 62 and 64. A claim of 420.50 rounds to 421 and reduces payable VAT to 1,679. With two monthly claims of 420.49, quarterly line 61 is 841 and line 62 is 1,259 for the same quarterly output.

A final period without new invoices can still owe VAT. Prior deductions of 126, annual entitlement of zero and an asset difference of −3 give −129 on lines 53 and 63 and 129 payable on line 64.

## Edge cases

A refund of 420 without new sales gives −420 on line 62 and 420 on line 65. The form records an aggregate from the payer’s records. It cannot verify customs evidence, individual deadlines or duplicate claims in different months. The filer must verify customs assessments and any supporting schedules in EPO. Supplementary claims go to the full deduction column. Handle additional reduced-column claims, amendments, registration changes and cases requiring special attachments separately. A quarterly supplement does not pull in separate monthly supplements. Check the selected filing period before entering totals.

## Tests

[Annual settlement and provisional claims](../../../../../support/tax/countries/cz/vat/annual_settlement_test.go) · [Line 53 calculation](TAX-76-annual-vat-settlement.md)

[December HTTP, XSD and workbook](../../../../../tests/feature/vat_settlement_test.go) · [Annual and provisional deductions](../../../../../support/tax/countries/cz/vat/return_totals_test.go) · [Browser form](../../../../../tests/e2e/tests/vat-statements.spec.ts)

[Half-crown boundary and both signs](../../../../../support/tax/countries/cz/vat/return_totals_test.go#L35) · [Identified person](../../../../../support/tax/countries/cz/vat/return_totals_test.go#L50) · [Period isolation, schema-checked XML, spreadsheet and clearing](../../../../../tests/feature/vat_traveller_refunds_test.go#L10) · [Precision and future months](../../../../../tests/feature/vat_traveller_refunds_test.go#L44) · [Write permission](../../../../../tests/feature/vat_traveller_refunds_test.go#L57) · [Browser entry and reset](../../../../../tests/e2e/tests/vat-statements.spec.ts#L277)

[Supplement, access, precision, XSD and workbook](../../../../../tests/feature/vat_supplement_test.go) · [January 2027 return and refused 2028](../../../../../tests/feature/vat_supplement_test.go#L49) · [Period and reset](../../../../../tests/e2e/tests/vat-statements.spec.ts)
