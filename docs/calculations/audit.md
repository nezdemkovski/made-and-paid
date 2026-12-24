# Calculation audit · 23 December 2026

> **Historical snapshot.** The narrative predates the [scenario corrections](reviews.md#scenario-corrections). Status columns reflect the latest review. Use the [current register](README.md#all-rules) for the latest status of each rule.

[Register](README.md) · [Czechia](cz.md) · [File-by-file review](recheck.md) · [Change history](reviews.md)

## Coverage

The review used revision `c569ad6`. We traced shared documents and payments, Czech tax and export adapters, application actions, browser calculations, background jobs and source files previously excluded from the register. A second reader searched for missing branches in documents, inventory and reports. At this stage, 459 files linked directly to rules and 748 had exclusion reasons. The [file-by-file review](recheck.md) records the subsequent additions. Sixteen previously excluded files now have direct links.

The follow-up added 55 pages. These cover 11 document and settlement rules, 26 inventory, banking, scheduling, browser and report rules, seven operational rules and 11 Czech rules. One source file can implement many rules. File classification cannot prove that every branch has a page.

| Before the follow-up | Verified | Partial | Mismatch | Product | Total |
|---|---:|---:|---:|---:|---:|
| Previously partial or unverified | 16 | 52 | 12 | 24 | 104 |
| Previously verified, mismatched or internal | 15 | 0 | 8 | 306 | 329 |
| Newly documented | 3 | 3 | 3 | 46 | 55 |
| Total | 34 | 55 | 23 | 376 | 488 |

Each comparison is limited to the period and facts on its page. A product rule can sit beside a regulated calculation. For example, the number of warnings is a product choice even when the underlying deduction has statutory conditions. A partial result identifies an unresolved question. An implementation can pass its existing tests and still differ from the cited rule.

## Initial discrepancies

The initial 23 affected pages include related causes. REP-20 and REP-21 both cover turnover composition. REP-22 and WEB-29 concern the default and the input constraint for the same threshold. Prospective examples apply to the published 2027 rules.

| Rule | Counterexample or limit |
|---|---|
| [ACT-16](shared/actions/ACT-16-expense-cash-voucher.md) | A cash outflow of 40 against an expense of 120 prints a voucher for 120. |
| [ACT-17](shared/actions/ACT-17-invoice-cash-receipt.md) | An unpaid invoice can produce a receipt showing the full amount as paid. |
| [DOC-12](shared/documents/DOC-12-cross-border-zero-rate-classification.md) | A German VAT ID can trigger an intra-EU category for goods retained in Prague. |
| [DOC-26](shared/payments/DOC-26-vat-balance-after-advances.md) | A positive settlement after a change from 15% to 12% yields 9 VAT where the remaining base requires 12. |
| [DOC-49](shared/payments/DOC-49-automatic-final-invoice-date.md) | Automatic final issuance uses payment day even when ordinary goods are delivered later. |
| [REP-20](countries/cz/vat/REP-20-annual-vat-turnover-source.md) | The invoice query includes a one-off disposal of a fixed asset outside ordinary activity. |
| [REP-21](countries/cz/vat/REP-21-turnover-after-reverse-charge.md) | Subtracting all reverse-charge amounts does not classify the place and nature of each supply. |
| [REP-22](countries/cz/vat/REP-22-turnover-limit-progress.md) | The second default is 2,536,000 instead of 2,536,500. |
| [WEB-29](countries/cz/vat/WEB-29-turnover-threshold-controls.md) | The step of 1,000 prevents setting 2,536,500 in the form. |
| [TAX-06](countries/cz/income-tax/TAX-06-housing-loan-interest.md) | Two consecutive six-month loan periods are treated as six months in total. |
| [TAX-10](countries/cz/income-tax/TAX-10-personal-and-spouse-credits.md) | The 2027 calculation omits the credit for a qualifying first mandatory EET registration. |
| [TAX-14](countries/cz/income-tax/TAX-14-insurance-month-counts.md) | A full qualifying month of sickness benefit remains in the health minimum. |
| [TAX-18](countries/cz/income-tax/TAX-18-flat-tax-installments.md) | The flat-tax annual amount assumes twelve months even for a part-year entrant. |
| [TAX-20](countries/cz/income-tax/TAX-20-income-tax-advance-entry.md) | Only quarter-end months accept the income tax component of a monthly flat-tax payment. |
| [TAX-23](countries/cz/vat/TAX-23-vat-filing-document-selection.md) | An ordinary purchase can enter the January return before the document arrives in February. |
| [TAX-24](countries/cz/vat/TAX-24-monthly-and-quarterly-vat-periods.md) | The generator accepts a quarterly control statement for a legal person. |
| [TAX-25](countries/cz/vat/TAX-25-vat-partner-region.md) | The customer region can differ from the place of supply for a real estate service. |
| [TAX-29](countries/cz/vat/TAX-29-ordinary-vat-sales.md) | A qualifying goods export can go to line 26 instead of 22. |
| [TAX-49](countries/cz/eet/TAX-49-eet-sale-amount.md) | The full sale can include an already registered advance a second time. |
| [TAX-52](countries/cz/eet/TAX-52-eet-delivery-attempts.md) | A local failure before transmission can cause the first network send to be marked as a resend. |
| [SUP-46](countries/cz/isdoc/SUP-46-isdoc-export-currency-fields.md) | A non-tax ISDOC can omit the explicit false flag on its lines. |
| [TAX-59](countries/cz/banking/TAX-59-qr-payment-message-length.md) | Truncating a QR message can leave a prohibited trailing space. |
| [TAX-69](countries/cz/vat/TAX-69-epo-address-fields.md) | A five-character orientation number reaches an XML attribute that allows four. |

A separate product risk appears in [WEB-91](shared/browser/WEB-91-foreign-price-fallback-in-the-inventory-picker.md). When no foreign price exists, the picker can copy the local amount into a foreign-currency line without conversion. This was traced in source. The browser flow remains untested.

## Checks and limits

- The [focused Go command](README.md#reading-the-evidence) passed in 22 packages. Peppol has no package tests.
- Direct calls exercised loan caps, the prospective EET credit, a nine-month flat-tax snapshot, VAT settlement after a rate change, QR truncation and the EPO serializers. Inputs and outputs are recorded on the linked pages. These one-off probes are separate from the permanent test suite.
- Synthetic DPHDP3, DPHKH1 and DPHSHV files passed xmllint against the [return](../../tests/feature/testdata/epo/dphdp3.xsd), [control statement](../../tests/feature/testdata/epo/dphkh1.xsd) and [recapitulative statement](../../tests/feature/testdata/epo/dphshv.xsd) schemas. The quarterly control statement passed despite the period restriction. A separate DPHDP3 address probe failed the schema as expected.
- The checks did not submit filings, contact a production EET endpoint or exercise the full HTTP and database workflow. A test link may identify a related scenario without covering the exact counterexample.

## Follow-up on the 55 partial assessments

The same code revision was checked again on 23 December 2026. Each linked page includes the relevant source, the calculation and its limits. A counterexample establishes a mismatch for that case even when other parts agree. Unsupported transaction types and invalid XML are tracked alongside wrong amounts. Several rows can share a cause.

| Scope | Verified | Partial | Mismatch | Product | Total |
|---|---:|---:|---:|---:|---:|
| Reassessed rules | 6 | 0 | 49 | 0 | 55 |
| Register after the 55 assessments | 40 | 0 | 72 | 376 | 488 |

### Additional checks

The VAT probes called the Go serializer with synthetic documents and a Czech legal-person profile for January 2026. The four current and historical rate examples passed the local control statement schema. Four boundary cases failed schema validation. The name-length case used a natural person.

| Rule | Input | Observed result |
|---|---|---|
| [SUP-41](countries/cz/vat/SUP-41-epo-filer-field-limits.md) | A 31-character given name | The DPHDP3 field permits 30. |
| [TAX-33](countries/cz/vat/TAX-33-vat-return-line-rounding.md) | A line sum of 99,999,999,999,999.50 | The rounded result needs 15 digits. DPHDP3 permits 14. |
| [TAX-37](countries/cz/vat/TAX-37-eu-recapitulative-statement.md) | An EU sale without a supply code | The writer emitted an empty numeric attribute in DPHSHV. |
| [TAX-56](countries/cz/vat/TAX-56-epo-monetary-field-formatting.md) | Two offsetting domestic reverse-charge bases | DPHKH1 A.1 lost its required zero base. |

A successful schema check tests XML structure. For example, [TAX-36](countries/cz/vat/TAX-36-reverse-charge-control-statement.md) passes the schema while merging supplies that require separate codes. The probes did not submit returns to a tax authority.

### How to interpret the findings

- **Calculation and export differences.** [DOC-54](shared/documents/DOC-54-vat-selection-in-expense-isdoc-exports.md) reproduced different totals for one expense under two buyer VAT settings. The XML passed the schema in both cases. The HTTP download flow was not exercised. Peppol comparisons inspected UBL values without a full Schematron run.
- **Missing business inputs.** [TAX-03](countries/cz/income-tax/TAX-03-percentage-expense-allowance.md) needs separate rates for distinct activities. [TAX-34](countries/cz/vat/TAX-34-vat-payable-or-refundable.md) needs a qualifying line 61 refund. These examples compare a complete statutory calculation with the inputs the application can represent.
- **Shared causes.** The 2026 passenger-car cap affects REP-04, SUP-39 and TAX-28. The conversion of a rounded foreign net price affects DOC-19, DOC-43 and TAX-40. Count affected rules separately from fixes.
- **Adapter limits.** The expanded-year, fallback identifier and synthetic tax-rate probes test what the import or export adapter accepts. They do not measure how frequently users encounter those inputs.

### Questions still open within rules that have a counterexample

The [field overflow](countries/cz/vat/TAX-33-vat-return-line-rounding.md) is reproducible. The legal treatment of negative half-crown ties on individual lines remains unclear. The [missing exempt rent](countries/cz/vat/SUP-40-epo-return-presence-flags.md) leaves a nonzero amount out of section C. For a different case where every line rounds to zero or corrections fully cancel, an authoritative interpretation of the presence flag is still needed. The [installment export](countries/cz/isdoc/SUP-51-isdoc-payment-instructions.md) loses a second due date. The denomination of a foreign PaidAmount needs separate confirmation.

### Additional discrepancies

| ID | Original finding | Current status |
|---|---|---|
| [DOC-08](shared/documents/DOC-08-exchange-rate-lookup.md) | Replacing a fixed quote also changes the lookup for an earlier accounting period. | Verified |
| [DOC-09](shared/documents/DOC-09-document-exchange-rate.md) | An edit that moves the tax point can retain the original daily quote. | Verified |
| [DOC-11](shared/documents/DOC-11-vat-mode-selection.md) | A domestic private customer can receive a reverse-charge calculation with zero supplier VAT. | Verified |
| [DOC-19](shared/documents/DOC-19-local-currency-totals.md) | EUR 1 gross at 25 can become CZK 25.11 after conversion of the rounded net price. | Verified |
| [DOC-21](shared/documents/DOC-21-correction-direction.md) | A positive correction containing a negative line can be exported as a credit. | Verified |
| [DOC-23](shared/payments/DOC-23-payment-split-across-vat-rates.md) | An advance earmarked for one supply is spread across multiple tax rates. | Verified |
| [DOC-24](shared/payments/DOC-24-tax-document-for-an-advance-payment.md) | Deferred issuance copies the receipt date into the issue date. | Verified |
| [DOC-27](shared/payments/DOC-27-local-settlement-by-vat-group.md) | After a rate change, local settlement gives 240 VAT instead of 300 for the stated advance. | Verified |
| [DOC-30](shared/payments/DOC-30-local-value-of-a-payment.md) | A future payment can retain the entry-day fixing when the business uses daily rates. | Verified |
| [DOC-37](shared/payments/DOC-37-payment-completion-date.md) | A tolerated 1.99 shortfall can trigger a paid date without full discharge. | Verified |
| [DOC-43](shared/documents/DOC-43-electronic-invoice-preparation.md) | For the same EUR 1 gross invoice, ISDOC and UBL report 4.36 and 4.25 CZK VAT. | Verified |
| [DOC-54](shared/documents/DOC-54-vat-selection-in-expense-isdoc-exports.md) | Rebuilding a non-payer buyer’s expense for ISDOC can reduce 121 payable to 100. | Verified |
| [REP-03](shared/reports/REP-03-reportable-expenses.md) | The document flag cannot separate a 600 business share from a 400 private share on one bill. | Verified |
| [REP-04](shared/reports/REP-04-expenses-after-deductible-vat.md) | The report can deduct 252,000 instead of 168,000 on a capped 2026 vehicle purchase. | Verified |
| [REP-05](shared/reports/REP-05-cash-receipts-and-payments.md) | A manual local payment amount can carry a 20 CZK conversion difference into the tax estimate. | Verified |
| [REP-07](shared/reports/REP-07-linked-payment-tax-source.md) | An unlinked partial payment can consume all the VAT on a pro forma in the first period. | Verified |
| [REP-08](shared/reports/REP-08-paid-cost-after-partial-vat-deduction.md) | Two half payments allocate 0.22 of unrecoverable VAT against an actual 0.21. | Verified |
| [REP-47](shared/inventory/REP-47-moving-average-acquisition-cost.md) | Separate freight can leave the stock average at 110 instead of 120 unless allocated in advance. | Verified |
| [REP-48](shared/inventory/REP-48-stock-valuation-after-issues.md) | The cost view omits an inventory write-down from 220 to 170 at the stated selling costs. | Verified |
| [SUP-38](countries/cz/vat/SUP-38-eu-vat-grouping-key.md) | Dots in a VAT ID can split a single EU customer group, taking the rounded total from 21 to 22. | Verified |
| [SUP-39](countries/cz/vat/SUP-39-proportional-purchase-reporting.md) | The capped car example also overstates the B.2 amount by 84,000. | Verified |
| [SUP-40](countries/cz/vat/SUP-40-epo-return-presence-flags.md) | An exempt residential lease with 15,000 reportable on line 50 produces an empty-section flag. | Partial |
| [SUP-41](countries/cz/vat/SUP-41-epo-filer-field-limits.md) | A 31-character given name passes the serializer but fails the 30-character XML limit. | Verified |
| [SUP-45](countries/cz/isdoc/SUP-45-isdoc-tax-and-unit-defaults.md) | An ISDOC import loses the distinction between an untaxed line and zero-rated VAT. | Verified |
| [SUP-47](countries/cz/isdoc/SUP-47-isdoc-document-identity.md) | Two supplier registrations can yield the same fallback document ID when no explicit UUID is supplied. | Verified |
| [SUP-48](countries/cz/isdoc/SUP-48-isdoc-line-rates-and-unit-prices.md) | A synthetic rate of 12.04% becomes 12% on the exported line and stays 12.04% on its subtotal. | Verified |
| [SUP-51](countries/cz/isdoc/SUP-51-isdoc-payment-instructions.md) | The adapter collapses two installments into one payment at the earlier date. | Verified |
| [TAX-02](countries/cz/income-tax/TAX-02-income-and-expense-recognition.md) | A known December service billed in January can fall in the wrong accrual year. | Verified |
| [TAX-03](countries/cz/income-tax/TAX-03-percentage-expense-allowance.md) | One percentage for the whole year cannot represent two activities at different rates. | Verified |
| [TAX-05](countries/cz/income-tax/TAX-05-gift-deduction-threshold.md) | A gift of 801 passes on 40,000 business profit but fails on a combined base of 100,000. | Verified |
| [TAX-11](countries/cz/income-tax/TAX-11-child-credits-and-bonus.md) | Omitted qualifying wages can remove a child bonus of 15,204. | Verified |
| [TAX-16](countries/cz/income-tax/TAX-16-social-insurance-contribution.md) | The 2026 pensioner example omits a claimed social contribution discount of 21,450. | Verified |
| [TAX-28](countries/cz/vat/TAX-28-partial-vat-deduction.md) | For a qualifying capped vehicle in 2026, 40% use yields a 252,000 deduction instead of 168,000. | Verified |
| [TAX-30](countries/cz/vat/TAX-30-reverse-charge-sales.md) | An EU goods sale with no supply code falls through to the service line. | Verified |
| [TAX-31](countries/cz/vat/TAX-31-reverse-charge-purchases.md) | A property service from a German supplier can be placed on line 5 instead of 12. | Verified |
| [TAX-32](countries/cz/vat/TAX-32-input-vat-return-lines.md) | The reduced-entitlement coefficient cannot be recorded separately from proportional business use. | Verified |
| [TAX-33](countries/cz/vat/TAX-33-vat-return-line-rounding.md) | Rounding a large accumulated base can exceed the 14-digit XML limit. | Partial |
| [TAX-34](countries/cz/vat/TAX-34-vat-payable-or-refundable.md) | The totals omit a qualifying traveller refund on line 61. | Verified |
| [TAX-36](countries/cz/vat/TAX-36-reverse-charge-control-statement.md) | One document-level code merges distinct domestic reverse-charge supplies in A.1. | Verified |
| [TAX-37](countries/cz/vat/TAX-37-eu-recapitulative-statement.md) | An unclassified EU sale produces an empty numeric code in the recapitulative statement. | Partial |
| [TAX-39](countries/cz/currency/TAX-39-cnb-rate-per-currency-unit.md) | A replayed Friday fixing is still accepted the next working week. No stale live response was observed. | Verified |
| [TAX-40](countries/cz/currency/TAX-40-invoice-conversion-into-local-currency.md) | The converted gross amount diverges from the agreed gross price, as in DOC-19. | Verified |
| [TAX-41](countries/cz/currency/TAX-41-advance-settlement-in-local-currency.md) | Reordering advance issue dates can reverse the wrong historical exchange rate. | Verified |
| [TAX-50](countries/cz/eet/TAX-50-eet-reversal-amount.md) | A refund recorded later by cancellation uses the cancellation timestamp. | Verified |
| [TAX-51](countries/cz/eet/TAX-51-eet-receipt-amount-and-time.md) | The 2027 repeated autumn hour serializes two distinct instants with one offset. | Verified |
| [TAX-56](countries/cz/vat/TAX-56-epo-monetary-field-formatting.md) | A zero total removes the mandatory A.1 base attribute. | Verified |
| [TAX-60](countries/cz/banking/TAX-60-qr-payment-account-and-currency-selection.md) | The QR encoder accepts a domestic account rejected by the account checker. | Verified |
| [TAX-64](countries/cz/isdoc/TAX-64-isdoc-calendar-date-extraction.md) | The parser drops a schema-valid expanded year and accepts a malformed date suffix. | Verified |
| [WEB-27](countries/cz/income-tax/WEB-27-advance-payment-prefill.md) | A full qualifying incapacity month can still suggest a health advance of 3,306. | Verified |

### Verified within the stated scope

| ID | Original finding | Current status |
|---|---|---|
| [DOC-15](shared/documents/DOC-15-vat-groups-and-invoice-totals.md) | The tested rate groups, rounding adjustment and prepaid amounts reconcile. | Verified |
| [DOC-18](shared/documents/DOC-18-discount-by-vat-rate.md) | The percentage discount and resulting tax groups reconcile for inclusive and exclusive prices. | Verified |
| [SUP-11](shared/services/SUP-11-payment-code-priority.md) | For the tested EUR transfer the country preference selects a supported QR format. | Verified |
| [SUP-43](countries/cz/isdoc/SUP-43-isdoc-currency-and-total-selection.md) | Local and foreign round trips recover gross and tax independently of the payable balance. | Verified |
| [TAX-26](countries/cz/vat/TAX-26-vat-rate-bands.md) | Current rates and eligible historical corrections use the expected control statement bands. | Verified |
| [TAX-44](countries/cz/isdoc/TAX-44-isdoc-advance-allocation.md) | The exporter reconciles supplied claimed amounts, distinct deposits and a rounding residual. | Verified |
