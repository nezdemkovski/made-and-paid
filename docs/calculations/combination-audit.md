# Czech calculation scenarios · 24 December 2026

[Register](README.md) · [Czechia](cz.md) · [SQL map](sql.md) · [Prior findings](audit.md)

The baseline review examined 112 of 491 rules with a legal or format comparison. The other 379 describe product behavior. The [current register](README.md#all-rules) records the disposition of each rule. Multiple examples can share one defect.

The first corrections verified 39 of 72 discrepancies. The follow-up verified 30 more within their stated scope. Three [interpretation questions](cz.md#current-discrepancies) remain. All 24 original regression scenarios now run in the regular test suite.

## Where to start

| Review | Rules | What ran |
|---|---:|---|
| [Invoices, settlement and ISDOC](document-audit.md) | 24 | Discount, tax, advance, credit, conversion and export scenarios including the 2024 rate change |
| [Personal income tax and insurance](income-tax-audit.md) | 24 | 66 combinations across 2025–27 plus comparisons where the estimator cannot express all relevant facts |
| [VAT filings](vat-audit.md) | 21 | Mixed rates, acquisitions, reporting periods, identification status, grouping and generated XML |
| [Reports, payments, stock, banking and EET](#reports-and-payments) | 43 | Go arithmetic, SQL on PostgreSQL, HTTP responses, wire serialization and source review |

## Reproduction

The original 24 failing checks have moved into the ordinary suite. The table counts those original checks by package. New examples exercise adjacent boundaries. Some scenarios require an explicit classification or date that the original input lacked. Passing the fixture establishes only the specified facts and period.

Run these commands from the repository root with the PostgreSQL test environment.

```sh
go test -count=1 -exec "$PWD/scripts/parallel-feature-tests.sh" ./...
scripts/financial-coverage.sh
node scripts/calculations.mjs HEAD
```

| Audit package | Original regressions | Evidence |
|---|---:|---|
| Documents | 3 | [Two rate transitions, correction direction, fixed gross FX](../../support/documents/czech_vat_regression_test.go) |
| Income tax | 8 | [Missing facts, annual limits and eligibility](../../support/tax/countries/cz/incometax/income_scenarios_test.go) |
| VAT | 4 | [Period, payer status, zero group and control total](../../support/tax/countries/cz/vat/eligibility_test.go) |
| Reports | 1 | [Allocation across every two-part split of a crown](../../support/tax/reports/settlement_reconciliation_test.go) |
| EET | 1 | [Repeated Prague hour](../../support/tax/countries/cz/eet/clock_test.go) |
| QR payment | 2 | [Invalid account and message whitespace](../../support/tax/countries/cz/spayd/payment_validation_test.go) |
| Feature | 5 | [Four HTTP scenarios](../../tests/feature/cash_records_test.go) and [one SQL comparison](../../tests/feature/car_deduction_test.go) |

## Reports and payments

The results below preserve the original reproductions **before corrections**. Follow the individual rule links for current behavior, sources and limits. No live filing, EET submission or bank payment was made.

- Cash printouts now require a booked cash movement. The passenger-car limit precedes the business share. Cumulative payment allocation reconciles the last installment.
- The second turnover default is 2,536,500 CZK. Existing saved thresholds are preserved. The report distinguishes classified turnover from estimates.
- A future payment cannot silently consume today’s daily fixing. Publication validity follows Czech working days. QR payment codes validate bank identifiers and trim after message truncation.
- EET serialization retains the transaction offset. A local certificate failure does not consume the first transmission. Applied advances reduce the amount reported at final issuance.

### Cash records, deductions and payments

| Rules | Evidence and limits |
|---|---|
| [ACT-16](shared/actions/ACT-16-expense-cash-voucher.md), [ACT-17](shared/actions/ACT-17-invoice-cash-receipt.md) | **HTTP.** [The cash ledger](../../tests/feature/cash_records_test.go#L10) debited 40 on 5 November 2026 against a 120 expense. The voucher showed 120 and 2 November. An unpaid invoice produced a 500 receipt amount. [Accounting Act § 11](https://www.zakonyprolidi.cz/cs/1991-563#p11) concerns the recorded transaction. [Civil Code § 1949](https://www.zakonyprolidi.cz/cs/2012-89#p1949) concerns confirmation of performance. The tests inspect print data before rendering. |
| [REP-03](shared/reports/REP-03-reportable-expenses.md), [REP-04](shared/reports/REP-04-expenses-after-deductible-vat.md) | **SQL.** [56 combinations](../../tests/feature/report_deduction_matrix_test.go) cross payer status, reverse charge, credit sign and seven deduction inputs. On ordinary VAT of 21.01 the 50% deductible amount is 10.51. The generic formula lacks the selected-car cap. [GFŘ example 2](https://financnisprava.gov.cz/assets/cs/prilohy/d-seznam-dani/2032-24-Informace-GFR-k-uplatnovani-DPH-u-vybraneho-osobniho.pdf#page=2) applies 40% to 420,000 under [§ 72(3)](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p72). The [query](../../tests/feature/car_deduction_test.go) applies it to 630,000, leaving 3,378,000 instead of 3,462,000. This comparison concerns acquisition cost. Eligibility for an immediate expense and private-use allocation require separate evidence under [Income Taxes Act § 24](https://www.zakonyprolidi.cz/cs/1992-586#p24). The query lacks an asset classification input. |
| [REP-07](shared/reports/REP-07-linked-payment-tax-source.md), [DOC-23](shared/payments/DOC-23-payment-split-across-vat-rates.md) | **HTTP and review.** Two payments of 121 against 242 for a specified domestic 21% supply straddle December 2024 and January 2025. [With linked tax documents](../../tests/feature/payment_advances_test.go#L29) each shows 100 net and 21 VAT. [Automatic final invoice](../../tests/feature/cash_records_test.go#L47) shows 79 and 42, then 121 and 0. [§ 20a](https://www.zakonyprolidi.cz/cs/2004-235#p20a) requires sufficient knowledge of supply, rate and place. A mixed-rate payment also needs its contractual allocation. The paid report has a separate path from the return. |
| [REP-08](shared/reports/REP-08-paid-cost-after-partial-vat-deduction.md) | **Go.** [385 combinations](../../support/tax/reports/settlement_matrix_test.go) of signed document VAT, earlier payment and next movement conserve net plus VAT under the VAT-first policy. A different [self-assessed cost path](../../support/tax/reports/settlement_reconciliation_test.go) fails for two equal halves in both directions among 198 signed splits. Each 0.50 allocates 0.11 of the same 0.21 tax. The extra cent is an arithmetic discrepancy. [§ 75](https://www.zakonyprolidi.cz/cs/2004-235#p75) addresses the deduction percentage and does not specify this cash allocation policy. |
| [DOC-37](shared/payments/DOC-37-payment-completion-date.md) | **Review.** [Payment status](../../actions/invoice_payments.go#L277) can be forced after a short payment. [Civil Code §§ 1908 and 1957](https://www.zakonyprolidi.cz/cs/2012-89#p1957) require checking performance and the actual credit event. A status flag alone cannot document waiver of the remaining debt. |
| [DOC-24](shared/payments/DOC-24-tax-document-for-an-advance-payment.md), [DOC-49](shared/payments/DOC-49-automatic-final-invoice-date.md) | **Review.** [Advance processing](../../actions/invoice_payments.go) can reuse payment day for issue and supply. Under [§§ 20a–21](https://www.zakonyprolidi.cz/cs/2004-235#p21) and [§ 29](https://www.zakonyprolidi.cz/cs/2004-235#p29), distinguish a qualifying receipt, a later issue and actual delivery of ordinary goods. Delayed issue and delivery were not separately simulated. |

### Turnover and inventory

| Rules | Evidence and limits |
|---|---|
| [REP-20](countries/cz/vat/REP-20-annual-vat-turnover-source.md), [REP-21](countries/cz/vat/REP-21-turnover-after-reverse-charge.md) | **Review.** [Grouping](../../support/reportquery/turnover.go) knows the customer country and reverse-charge flag. [Turnover](../../support/tax/reports/turnover.go) subtracts all reverse charge. [§ 4a](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p4a) requires domestic place and qualifying supply, excluding incidental fixed-asset disposals outside ordinary activity. The two flags cannot establish those facts. |
| [REP-22](countries/cz/vat/REP-22-turnover-limit-progress.md), [WEB-29](countries/cz/vat/WEB-29-turnover-threshold-controls.md) | **HTTP and Go.** [12 correction cases](../../support/tax/reports/settlement_matrix_test.go) cross both supplied limits by ±0.01 or hit equality, with either customer flag. The strict comparison passes. The [HTTP default](../../tests/feature/cash_records_test.go#L35) is 2,536,000. At 2,536,100 the second [2026 statutory threshold](https://financnisprava.gov.cz/cs/dane/danovy-system-cr/popis-systemu) of 2,536,500 has not been crossed. The [form](../../resources/js/pages/Reports/Settings.tsx#L71) uses steps of 1,000 from zero. The first-limit flag does not compute a registration date. See [§ 6](https://www.zakonyprolidi.cz/cs/2004-235#p6) for exceptions and timing. |
| [REP-47](shared/inventory/REP-47-moving-average-acquisition-cost.md), [REP-48](shared/inventory/REP-48-stock-valuation-after-issues.md) | **Go and review.** [Nine valuations](../../support/tax/inventory/cost_matrix_test.go) cross three receipt cost allocations and three retail prices. Two units at 100 plus one at 130 average 110. Allocating 30 freight gives 120. [Stock sync](../../actions/inventory_moves.go#L599) selects stock lines, so separately invoiced freight needs allocation under [Decree 500/2002 § 49](https://www.zakonyprolidi.cz/cs/2002-500#p49). [Accounting Act §§ 25–26](https://www.zakonyprolidi.cz/cs/1991-563#p26) distinguish weighted issue cost from the lower closing valuation at inventory count. After one issue, 220 carrying cost exceeds 170 at sale price 90 less selling costs of 5 each. |

### Currency, invoice classification and payment codes

| Rules | Evidence and limits |
|---|---|
| [TAX-39](countries/cz/currency/TAX-39-cnb-rate-per-currency-unit.md), [DOC-08](shared/documents/DOC-08-exchange-rate-lookup.md), [DOC-09](shared/documents/DOC-09-document-exchange-rate.md), [DOC-30](shared/payments/DOC-30-local-value-of-a-payment.md), [REP-05](shared/reports/REP-05-cash-receipts-and-payments.md) | **Go and review.** [15 synthetic quotes](../../support/tax/countries/cz/cnb/rate_matrix_test.go) cross units of 1, 100 and 1,000 with future, same-day, weekend, seven-day and eight-day dates. [ČNB tables](https://www.cnb.cz/cs/financni-trhy/devizovy-trh/kurzy-devizoveho-trhu/kurzy-devizoveho-trhu/) extend over weekends and holidays. The parser accepts a seven-day-old quote even across business days. This check bypasses HTTP and does not establish that ČNB served a stale quote. [Accounting Act §§ 24c–24d](https://www.zakonyprolidi.cz/cs/1991-563#p24d), [VAT Act § 4](https://www.zakonyprolidi.cz/cs/2004-235#p4) and [Income Taxes Act § 38](https://www.zakonyprolidi.cz/cs/1992-586#p38) differ by event and method. The [cash query](../../support/reportquery/payments.go) uses the recorded local amount. Fixed rates, changed dates and manual overrides require separate evidence. |
| [DOC-07](shared/documents/DOC-07-effective-vat-rates.md), [DOC-11](shared/documents/DOC-11-vat-mode-selection.md), [DOC-12](shared/documents/DOC-12-cross-border-zero-rate-classification.md), [DOC-17](shared/documents/DOC-17-self-assessed-expense-vat.md) | **Go and review.** [Mixed-rate examples](../../support/documents/czech_vat_matrix_test.go) exercise 21% and 12% under [§ 47](https://www.zakonyprolidi.cz/cs/2004-235#p47). [Self-assessment](../../support/documents/totals_test.go) keeps tax outside the supplier balance. Eligibility still requires facts under [§ 92a](https://www.zakonyprolidi.cz/cs/2004-235#p92a). [Classification](../../support/documents/gobl.go) cannot establish actual movement under [§ 64](https://www.zakonyprolidi.cz/cs/2004-235#p64) from customer details alone. |
| [DOC-43](shared/documents/DOC-43-electronic-invoice-preparation.md), [DOC-54](shared/documents/DOC-54-vat-selection-in-expense-isdoc-exports.md) | **Review.** [Expense reconstruction](../../actions/expense_documents.go) and [ISDOC totals](../../support/tax/countries/cz/isdoc/amounts.go) need to preserve the supplier's VAT and distinguish paid amounts from deductible advances. See [§ 29](https://www.zakonyprolidi.cz/cs/2004-235#p29), [ISDOC A.6](https://isdoc.cz/6.0.2/doc/isdoc.html) and the [export review](document-audit.md). The original buyer-status example was not repeated through HTTP. |
| [TAX-46](countries/cz/banking/TAX-46-czech-iban-construction.md), [TAX-47](countries/cz/banking/TAX-47-czech-account-validation.md), [TAX-60](countries/cz/banking/TAX-60-qr-payment-account-and-currency-selection.md) | **Go.** [Six prefix and account combinations](../../support/tax/countries/cz/spayd/payment_matrix_test.go) distinguish two independent checks and a zero account under [ČNB Decree 169/2011](https://www.cnb.cz/export/sites/cnb/cs/legislativa/.galleries/vyhlasky/vyhlaska_169_2011.pdf#page=3). [The fallback encoder](../../support/tax/countries/cz/spayd/payment_validation_test.go) still accepts 12/0100 and emits CZ6801000000000000000012 despite failed domestic validation. No claim about acceptance by a specific bank. |
| [TAX-48](countries/cz/banking/TAX-48-qr-payment-amount.md), [TAX-59](countries/cz/banking/TAX-59-qr-payment-message-length.md), [DOC-42](shared/documents/DOC-42-payment-qr-amount.md), [SUP-11](shared/services/SUP-11-payment-code-priority.md), [SUP-12](shared/services/SUP-12-payment-reference-limits.md) | **Go and review.** [36 QR payloads](../../support/tax/countries/cz/spayd/payment_matrix_test.go) cross two account spellings, CZK and EUR, three amounts and message lengths 59–61 with a ten-digit reference. [QR Platba](https://qr-platba.cz/pro-vyvojare/specifikace-formatu/) allows an optional ten-character amount and up to 60 message characters. 9,999,999.99 fits, 10,000,000.00 omits AM. [Truncating at a space](../../support/tax/countries/cz/spayd/payment_validation_test.go) leaves forbidden trailing whitespace. [EPC](../../support/tax/epc/epc.go) uses the [331-byte payload limit](https://www.europeanpaymentscouncil.eu/sites/default/files/kb/file/2022-09/EPC069-12%20v3.0%20Quick%20Response%20Code%20-%20Guidelines%20to%20Enable%20the%20Data%20Capture%20for%20the%20Initiation%20of%20an%20SCT_0.pdf#page=4). Encoder priority is a product choice. |

### EET for 2027

These checks use the [published act](https://eet.gov.cz/cs/zakon-o-evidenci-trzeb-byl-vyhlasen-ve-sbirce-zako-1346) and [implementation guidance](https://eet.gov.cz/assets/cs/cmsmedia/Metodicky_pokyn_EET_2-0_verze_1-0.pdf) for covered transactions from January 2027. They make no determination that an individual transaction is covered.

| Rules | Evidence and limits |
|---|---|
| [TAX-49](countries/cz/eet/TAX-49-eet-sale-amount.md), [TAX-50](countries/cz/eet/TAX-50-eet-reversal-amount.md) | **Review.** [§§ 8 and 16](https://www.zakonyprolidi.cz/cs/2026-180#p8) address partial refunds and the timing of covered payments. [The writer](../../actions/eet.go#L350) takes the invoice total and current time. [Storno](../../actions/eet.go#L405) negates the original total once. A 200 refund of 1,210 needs a separate negative 200 event. |
| [TAX-51](countries/cz/eet/TAX-51-eet-receipt-amount-and-time.md), [TAX-61](countries/cz/eet/TAX-61-eet-identifier-length-checks.md) | **Go.** [Ten serialized examples](../../support/tax/countries/cz/eet/clock_test.go) combine sale and refund with five UTC instants. Both signs preserve the amount. For 31 October 2027 at 01:30 UTC, the sender emits 02:30 +02 instead of 02:30 +01. [Interface 1.2b](https://eet.gov.cz/assets/cs/cmsmedia/pro-vyvojare/EET_popis_rozhrani_v1.2b_EN.pdf#page=25) requires a timestamp with offset. Existing [identifier tests](../../support/tax/countries/cz/eet/eet_test.go) exercise local syntax. |
| [TAX-52](countries/cz/eet/TAX-52-eet-delivery-attempts.md), [TAX-62](countries/cz/eet/TAX-62-eet-verification-payment.md) | **Review.** [The sender](../../support/eet/eet.go) selects verification or production and derives retry status from attempts. A local failure can consume an attempt without transmitting. [Interface §§ 3.3.3.3–4](https://eet.gov.cz/assets/cs/cmsmedia/pro-vyvojare/EET_popis_rozhrani_v1.2b_EN.pdf#page=23) distinguishes these flags. No live retry, verification or [48-hour outage](https://eet.gov.cz/cs/zacinam-s-eet/chyby-a-jejich-reseni) simulation. |
| [SUP-42](countries/cz/eet/SUP-42-eet-timing-boundaries.md), [TAX-53](countries/cz/eet/TAX-53-eet-renewal-window.md) | **Review.** [Certificate renewal](../../actions/eet_renewal.go) enters the queue within 30 days or on pending work. [CA procedures](https://eet.gov.cz/assets/cs/cmsmedia/pro-vyvojare/CAEET_postupy_zadost_certifikat_v2.pdf#page=5) require a still-valid certificate and constrain the request token lifetime to five minutes. The queue horizon is an application decision. No real certificates were requested. |

## Remaining scope

The scenarios cover finite input sets. They do not exhaust arbitrary invoices, ordering of concurrent events, historical legal versions, changes in classification, live authority acceptance or the browser input space. Cases where the model cannot express all facts should be reviewed before changing a formula. The original rule pages retain their dated scope and sources. The income-tax review notes where the official legal collection was unavailable and a consolidated text was used.
