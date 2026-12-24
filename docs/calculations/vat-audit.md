# Czech VAT filings · 24 December 2026

This review covers ordinary Czech filings for 2026. Amounts are in CZK. Four failures reproduced before the fixes now pass in the ordinary test suite. PostgreSQL, XML schema and browser tests cover the export path. No return was submitted. The checks cannot establish portal acceptance, live registrations or the actual facts behind each document.

## Authority and eligibility

The [2026 text of Act 235/2004 Sb.](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101) supplies the statutory rules. The Ministry of Finance publishes the field definitions for [DPHDP3, 11 August](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3), [DPHKH1, 20 November](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHKH1) and [DPHSHV, 11 August](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHSHV), all dated 2026.

- **Return.** Under [§ 101(1), (3)–(5)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p101), an ordinary established payer files even without tax due. A payer without a domestic seat or establishment has a narrower duty. An identified person with no obligation to declare tax need not report that absence. A zero balance alone cannot establish eligibility. For example, output and deductions may offset.
- **Control statement (KH).** [Financial Administration guidance on who files](https://financnisprava.gov.cz/cs/dane/dane/dan-z-pridane-hodnoty/kontrolni-hlaseni-DPH/kdo-podava-kontrolni-hlaseni) and [§§ 101c–101e](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p101c) require a triggering transaction for a regular statement. Only payers qualify. Legal persons report monthly within 25 days after month end. Natural persons follow their VAT return deadline. A response to an authority request under § 101g is separate.
- **Recapitulative statement (SH).** [Government VIES guidance](https://portal.gov.cz/sluzby-vs/podani-souhrnneho-hlaseni-vies-S20032) and [§ 102(1)–(7)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p102) distinguish qualifying goods, transfers, middle-person sales, services and call-off stock. An identified person reports qualifying § 9(1) services including sufficiently specified prepayments, or a middle-person sale, by the 25th day after the relevant month. The service must qualify for recipient taxation and cannot be exempt there. A payer normally reports monthly within 25 days. A payer reporting only § 102(1)(d) services follows the return deadline. If a quarterly service filer adds qualifying goods in November, October and November must be handled individually by the November reporting deadline, with monthly reporting through December. A quarter-only calculation lacks that history.

[Document selection](../../actions/vat_statements.go#L217) reads stored tax rows. The [period input](../../actions/vat_statements.go#L430) uses the current mode when no eligible documents exist. Otherwise any payer snapshot makes the period a payer period. [The period summary](../../support/tax/countries/cz/cz.go#L111) includes KH for payer periods and adds SH when groups exist. [Eligibility](../../support/tax/countries/cz/vat/eligibility.go#L24) supplies the [page](../../resources/js/pages/VatStatements/Index.tsx#L242) with reasons for blocked downloads. [File generation](../../actions/vat_statements.go#L562) independently repeats the check. For quarterly SH the query starts on 1 January. Earlier documents affect eligibility only. [Sections 99 and 99a](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p99) reserve the quarterly option for qualifying payers. The app lacks the payer’s actual election, complete registration history, exemption evidence and place-of-supply facts. A download option does not establish a filing obligation.

## Passing interactions

1. [Mixed acquisitions](../../support/tax/countries/cz/vat/filings_matrix_test.go#L8). German goods of 10,000 at 21% and 1,000 at 12%, plus an Austrian service of 5,000 at 21%, yield 3,270 output VAT. Under [§§ 72 and 75](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p72), assuming eligible business use of 40% for the goods and no claim on the service, lines 43–44 carry 840 + 48. The payer owes 2,382. An identified person owes 3,270. The payer's A.2 retains the full 16,000 base. A separate middle-person acquisition of 7,500 enters line 30 only. The fixture assumes correct transaction classification and supplied tax amounts.
2. [Same customer, two supply codes](../../support/tax/countries/cz/vat/filings_matrix_test.go#L48). Services of 300.10 and 100.20 yield 400 on return line 21 and 401 on SH code 3. A middle-person sale of 800.60 yields 801 on line 31 and SH code 2. Neither goes into domestic KH sales. DPHSHV requires upward rounding of the group value. DPHDP3 specifies integer fields. The return's nearest-crown rule here describes observed behaviour.
3. [Two-rate invoices](../../support/tax/countries/cz/vat/filings_matrix_test.go#L73). A gross 10,000 purchase enters B.3 and 10,000.01 enters B.2 before the 50% business share. The reduced bases become 2,303.57 and 2,303.58. The input VAT totals 840 and 552.86 by band, giving 1,393 excess. See [Financial Administration FAQ on proportional claims](https://financnisprava.gov.cz/cs/dane/dane/dan-z-pridane-hodnoty/kontrolni-hlaseni-dph/caste-dotazy-a-odpovedi) and DPHKH1 B.2/B.3. This assumes ordinary invoices, no special correction and no § 76 coefficient.

4. [Selected passenger car](../../support/tax/countries/cz/vat/proportional_test.go#L90). Under [§ 72(3)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p72) and [GFŘ section 8, examples 1–2](https://financnisprava.gov.cz/assets/cs/prilohy/d-seznam-dani/2032-24-Informace-GFR-k-uplatnovani-DPH-u-vybraneho-osobniho.pdf#page=5), cap input tax before multiplying by the § 75 business share. For a flagged car put into use in the same period, 3,000,000 × 40% gives a base of 1,200,000 and min(630,000, 420,000) × 40% gives 168,000 on lines 40 and 47 and KH B.2. Line 47 does not increase the deduction. An ordinary unmarked purchase at that share still gives 252,000. For [an EU purchase](../../support/tax/countries/cz/vat/proportional_test.go#L117) the full self-assessment remains in A.2 and output tax. The cap applies to input on line 43. Technical improvements, multiple advances, later use and § 76 coefficients require separate information.

## Reproduced gaps and corrections

| Regression | Before and after |
| --- | --- |
| [Quarterly goods SH](../../support/tax/countries/cz/vat/eligibility_test.go#L11) | A code 0 sale of 100 formerly produced monthly and Q4 XML. The quarterly request now fails. [HTTP history test](../../tests/feature/vat_statements_test.go#L474) verifies that June goods block Q4 service-only SH while Q1 and October exports remain available. |
| [Identified person KH](../../support/tax/countries/cz/vat/eligibility_test.go#L22) | Changing only taxpayer status formerly produced KH with two A.2 entries. The request now returns no XML. [Quarterly legal-person KH](../../support/tax/countries/cz/vat/eligibility_test.go#L127) is also blocked. |
| [Fully offset SH group](../../support/tax/countries/cz/vat/eligibility_test.go#L32) | A sale of 100 and credit of −100 formerly yielded a regular row without an amount. The retained row now writes pln_hodnota="0". DPHSHV requires this field on a non-cancellation row and disallows k_storno on regular SH. Whether to suppress the group entirely and how to count supplies after corrections remain open. |
| [Mixed A.2 reconciliation](../../support/tax/countries/cz/vat/eligibility_test.go#L47) | Adding a zero-rate 2,000 row to an 11,000 goods document previously inflated section C to 13,000. [Section C](../../support/tax/countries/cz/vat/control_statement.go#L96) now sums only the listed bands. A.2, C and return lines 3–4 all show 11,000. The former 2,000 difference exceeded the published DPHKH1 tolerance of 1,000. The fixture tests internal consistency without establishing the tax classification of the zero-rate item. |

[Additional PostgreSQL and XML checks](../../tests/feature/vat_classification_test.go#L9) cover receipt after month and year end, line 22 exports, line 50 rent, explicitly classified intra-Community goods, property-related services, declared supply counts and multiple codes on one number in A.1 and B.1. The [Financial Administration update on late receipts](https://financnisprava.gov.cz/cs/financni-sprava/novinky/novinky-2026/aktualizace-sdeleni-financni-spravy-cr-z-13042026) explains the rule in § 73. The [independent calculation cases](../../support/tax/countries/cz/vat/zero_treatment_test.go#L10) also reject a six-digit count overflow. Temporary mutations changed these routes, grouping, count and B.1 VAT amounts. Each failed the corresponding scenario.

## EU and Czech filing review

The following cases isolate the decisions that remain open after checking the EU and Czech sources on 24 December 2026. Preserve the form version, anonymised XML, validation message and authority reference with any future finding. A successful schema check establishes only the XML structure.

| Rule | Current output | Evidence still needed |
| --- | --- | --- |
| [SUP-40](countries/cz/vat/SUP-40-epo-return-presence-flags.md) | Empty rounded sections use N. Monetary adjustments alone retain A with a review prompt. | Confirm the section C flag when the only amount is a line 53 or 60 adjustment. |
| [TAX-33](countries/cz/vat/TAX-33-vat-return-line-rounding.md) | Two bases totalling −20.50 produce `obrat23="-21"`. | A Czech signed calculation example or rule must distinguish −21 from −20. Either fits the field. |
| [TAX-37](countries/cz/vat/TAX-37-eu-recapitulative-statement.md) | A December goods credit notified in January moves to January SH only. A sale and equal credit in the same period retain a zero row with two supplies by default. | Confirm the count for a credit affecting multiple deliveries and whether to retain a fully offset group under model 7. |

## EPO test mode

On 24 December 2026 we ran 37 synthetic checks using the [official validation interface, pages 4–6](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/PodatelnaEPO.pdf#page=6). Every request used `test=1`. No filing was made. Thirty-six responses included `TEST_REZIM`. The deliberately fractional integer field stopped at structure validation with type S. Comparisons below isolate the named field. Earlier fixtures also produced unrelated diagnostics for missing representative and office details. The repeated March controls with a complete synthetic header confirmed the empty section, both integer candidates and the zero group.

| Form and input | Observed EPO response |
| --- | --- |
| DPHDP3, empty monetary sections, including explicit zero amounts | A produced a type N diagnostic on `trans`. N on the empty return produced only the test marker with a complete header. |
| Nonzero taxable base, exempt line 50, traveller refund or provisional coefficient 70 | N produced a critical type K diagnostic on `trans`. A cleared it. |
| Zero provisional coefficient or annual coefficient of 0 or 70 alone | A produced type N on `trans`. N cleared it. |
| Standalone annual change +18 or asset adjustment +1, with matching totals | A produced type N on `trans`. N cleared it despite the actual amount. Check this conflict before filing. |
| DPHDP3, `obrat23` −21 or −20 with `dan23` −4 | Both returned only the test marker with a complete header. The value −20.50 produced type S. |
| DPHSHV, one ordinary row, code 0, count 2, amount 0 | Type N requested a value check. Omitting the value caused type K. Removing the only row without call-off stock caused type K. This does not decide which groups to include in a multi-row filing. |
| DPHSHV, credit −100, count 1 or 3 | Both produced the same type N value check. A zero count on the offset row produced an additional type N count diagnostic. |

A test marker confirms the test path. The validator cannot determine whether a transaction occurred, whether the declared count matches the underlying supplies or how an unrounded amount became an integer.

## Register coverage

The table distinguishes new checks from prior evidence. “Not retested” means no focused reproduction of that boundary in this audit, even where an existing unit test ran.

| Rule | Scope of this pass |
| --- | --- |
| [TAX-23](countries/cz/vat/TAX-23-vat-filing-document-selection.md) | Receipt crosses both month and year boundaries. February B.2 retains the original DPPD. Reverse charge stays in January. |
| [TAX-24](countries/cz/vat/TAX-24-monthly-and-quarterly-vat-periods.md) | Quarterly SH with goods, later service quarters and legal-person KH blocked. Actual payer period election remains external. |
| [TAX-25](countries/cz/vat/TAX-25-vat-partner-region.md) | A German address with a Czech registration and explicit domestic reverse charge routes to A.1 and line 25. |
| [TAX-26](countries/cz/vat/TAX-26-vat-rate-bands.md) | Current 21% and 12% bands exercised together. Historical rates rely on existing tests. |
| [TAX-28](countries/cz/vat/TAX-28-partial-vat-deduction.md) | Explicit car cap with ordinary and self-assessed purchases, 40% share, full use and unmarked controls. |
| [TAX-29](countries/cz/vat/TAX-29-ordinary-vat-sales.md) | Classified goods exports, intra-Community supplies and exemptions enter 22, 20 and 50 respectively. Mixed taxable rows stay separate. |
| [TAX-30](countries/cz/vat/TAX-30-reverse-charge-sales.md) | Lines 20, 21 and 31 exercised. Missing codes no longer produce an assumed service line. Both XML requests are blocked. |
| [TAX-31](countries/cz/vat/TAX-31-reverse-charge-purchases.md) | German supplier, Prague property, explicit special service. Tested both 12/13 and the A.2 country. |
| [TAX-32](countries/cz/vat/TAX-32-input-vat-return-lines.md) | Domestic and reverse-charge input bands exercised. Section 76 mixed input of 210 at 60% produces 126 on line 52, verified through PostgreSQL, XSD and XLSX. |
| [TAX-33](countries/cz/vat/TAX-33-vat-return-line-rounding.md) | Fourteen-digit carry and total overflow now blocked. Negative half-tie policy still unconfirmed. |
| [TAX-34](countries/cz/vat/TAX-34-vat-payable-or-refundable.md) | Payable, no deduction and excess exercised. Paid traveller refunds of 420 reduce 2,100 to 1,680. Monthly and quarterly totals, XML and XLSX were checked. |
| [TAX-35](countries/cz/vat/TAX-35-control-statement-detail-threshold.md) | Gross boundary across two rates with partial deduction exercised. |
| [TAX-36](countries/cz/vat/TAX-36-reverse-charge-control-statement.md) | A.1 groups three lines into two codes with one document number. Section C reconciles. B.1 splits by code and rate before the 50% deduction. Non-reconciling groups are rejected. |
| [TAX-37](countries/cz/vat/TAX-37-eu-recapitulative-statement.md) | The 99-group and 100-group XML fixtures both passed the [DPHSHV schema](../../tests/feature/testdata/epo/dphshv.xsd#L445) after omitting the optional row number beyond 99. One invoice covers four supplies. Count overflow, a credit and mixed taxable and intra-Community goods are exercised. |
| [TAX-56](countries/cz/vat/TAX-56-epo-monetary-field-formatting.md) | Mandatory zero amounts retained for A.1 and SH rows. Optional KH fields continue to omit zero. |
| [TAX-68](countries/cz/vat/TAX-68-epo-date-formatting.md) | Dates supplied to XML. Date format boundaries not independently retested. |
| [TAX-69](countries/cz/vat/TAX-69-epo-address-fields.md) | Street, number and orientation limits tested before export on all three forms. |
| [SUP-38](countries/cz/vat/SUP-38-eu-vat-grouping-key.md) | Punctuation and whitespace removed before grouping and ceiling. |
| [SUP-39](countries/cz/vat/SUP-39-proportional-purchase-reporting.md) | B.2, B.3, C and selected passenger car tested. Section 76 remains distinct. |
| [SUP-40](countries/cz/vat/SUP-40-epo-return-presence-flags.md) | An explicitly exempt lease emits Věta 5 and trans=A. Sub-crown sales and fully offset corrections with empty rounded fields use trans=N. See [EPO test mode](#epo-test-mode). |
| [SUP-41](countries/cz/vat/SUP-41-epo-filer-field-limits.md) | Given name and surname limits tested with Czech characters in all three exports. Office lookup remains external. |

## Reproduction

Run `go test -count=1 -cover ./support/tax/countries/cz/vat` for the regular suite. The four former audit failures now run without build tags. [Schema tests](../../tests/feature/vat_schemas_test.go#L32) use PostgreSQL and xmllint. The [browser scenario](../../tests/e2e/tests/vat-statements.spec.ts#L197) verifies that the page explains why a legal person cannot download quarterly KH. Temporary overlays independently altered eligibility, earlier-quarter history, proportional inputs, the car cap, group normalization, zero handling, A.2 totals, widths, rounding and the KH threshold. Each change failed its targeted test.
