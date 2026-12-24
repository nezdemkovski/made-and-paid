# TAX-31 · Reverse-charge purchases

[Register](../../../README.md) · [Czechia / vat](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Assign self-assessed bases and VAT to acquisition lines.

## Legal basis

**Scope** 2026

[DPHDP3 lines 3–6, 10–13 and 30](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3) distinguish [§ 9(1) services](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p9) from [§ 10 property-related services](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p10). For a non-established supplier check [§ 108](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p108) and whether the recipient owes Czech VAT.

[Financial Administration guidance on the UK transition and Northern Ireland](https://financnisprava.gov.cz/assets/cs/prilohy/d-seznam-dani/Info-dopady-BREXITu-na-DPH-od-20210101.pdf) keeps the UK within EU VAT treatment through 31 December 2020. From 2021 an XI registration can identify a Northern Irish movement of goods. It does not extend EU treatment to services.

[Official return instructions, page 2](https://financnisprava.gov.cz/assets/tiskopisy/5412_22.pdf#page=2) confirm the line selection for explicitly classified transactions. Code 3 means a general-rule service unless the special-service override applies. The calculation assumes the purchaser has established liability. Customs imports and an unknown supply type cannot be classified from these amounts.

## Current implementation

[Reverse-charge routing](../../../../../support/tax/countries/cz/vat/return.go#L20) · [Service validation](../../../../../support/tax/countries/cz/vat/documents.go#L99) · [A.2](../../../../../support/tax/countries/cz/vat/control_statement.go#L46)

## Formula and rounding

Use full local base and self-assessed tax. Domestic reverse charge uses 10/11. EU goods codes 0 and 1 use 3/4, code 2 as intermediary uses base only on 30. A foreign service explicitly marked under the special place rules uses 12/13. Other EU services use 5/6 and other non-EU purchases use 12/13. Apply the deduction separately.

For a GB partner from 2021 the filing classifier requires both an XI registration and a goods classification (intra-Community supply or reverse-charge codes 0, 1 or 2) for the EU route. A British service remains foreign. Confirm the movement of goods before entering the classification.

## Expected calculation and worked example

Work on Prague property by a German supplier without a Czech establishment, taxable to the Czech customer, has a base of 4,000 and VAT of 840. With special service selected, line 12 contains 4,000 and 840, A.2 keeps DE and the full eligible deduction on line 43 is 840.

## Edge cases

Check actual supplier registration, services outside the general rule, imports and mixed supplies. An unmarked EU transaction can still default to services. Goods and triangulation codes are incompatible with this special-service selection.

## Tests

[Northern Ireland regression](../../../../../support/tax/countries/cz/vat/zero_treatment_test.go)

[PostgreSQL and XML](../../../../../tests/feature/vat_classification_test.go#L72) · [Calculation test](../../../../../support/tax/countries/cz/vat/zero_treatment_test.go#L59) · [Filing audit](../../../vat-audit.md#register-coverage)
