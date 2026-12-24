# TAX-36 · Reverse-charge control statement

[Register](../../../README.md) · [Czechia / vat](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Place reverse-charge transactions into control statement sections and reconcile bases.

## Legal basis

**Scope** 2026

[DPHKH1 A.1 and B.1](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHKH1) require separate rows for different supply codes under one document number. A.2 and C cover specified foreign acquisitions and services. Determine liability separately under [§§ 92a and 108](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p92a).

The [Financial Administration control statement instructions, A.1 and B.1](https://financnisprava.gov.cz/assets/cs/prilohy/d-placeni-dani/Pokyny_k_vyplneni_elektronickeho_formulare_kontrolniho_hlase.pdf) specify one row per distinct code on the same document. The verified calculation covers a supplied valid code and reconciled CZK totals in those sections, including more than one rate under a single code. Classification against the period’s code list remains the filer’s responsibility.

## Current implementation

[Control statement](../../../../../support/tax/countries/cz/vat/control_statement.go#L46) · [Validated line bases](../../../../../actions/invoice_build.go#L262) · [SQL extraction](../../../../../actions/vat_statements.go#L212) · [2026_12_24_000006_record_vat_supply_details.go](../../../../../database/migrations/2026_12_24_000006_record_vat_supply_details.go)

[Purchase breakdown validation](../../../../../actions/expense_vat_breakdown.go) · [Purchase breakdown storage](../../../../../database/migrations/2026_12_24_000009_store_purchase_vat_breakdown.go)

## Formula and rounding

Issued domestic reverse charge uses A.1. On a CZK invoice without advances each supplied line code overrides the document code. Sum stored GOBL bases by code and retain the same invoice number. Require the bases to reconcile to the local subtotal. Section C uses the full line 25 base once. For received domestic reverse charge, [expenseVATBreakdown](../../../../../actions/expense_vat_breakdown.go#L23) computes GOBL totals per code in CZK and compares the base and tax per rate to the original document. B.1 displays each code’s full bands before any deduction adjustment. Foreign reverse charge enters A.2 and C except intermediary acquisitions.

## Expected calculation and worked example

One CZK invoice has lines of 650 and 350 using document code 5 and a 500 line overriding it with code 4. A.1 contains rows of 1,000 and 500 with the same invoice number. C contains 1,500.

For a purchase, code 5 has a base of 1,000 at 21%. Code 4 has 100 at 21% and 500 at 12%. B.1 lists 210 for code 5 and 21 plus 60 for code 4 under the same evidence number. At a 50% business share the return deductions are 115.50 and 30 before whole-koruna rounding.

## Edge cases

When using line overrides, each line needs its own code or a document default. Both directions require local currency and A.1 excludes advances. An expense with two different codes each covering 0.02 at 21% would round to zero VAT per code but 0.01 for the document. The application rejects the mismatch without storing the expense. Verify the code list for the period and review import cases separately.

## Tests

[PostgreSQL and XML](../../../../../tests/feature/vat_classification_test.go#L91) · [Calculation test](../../../../../support/tax/countries/cz/vat/zero_treatment_test.go#L49) · [Purchase XML and rejected mismatches](../../../../../tests/feature/vat_classification_test.go#L108) · [Purchase bands and deduction](../../../../../support/tax/countries/cz/vat/zero_treatment_test.go#L88) · [Filing audit](../../../vat-audit.md#register-coverage)
