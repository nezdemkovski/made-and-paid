# TAX-26 · VAT rate bands

[Register](../../../README.md) · [Czechia / vat](../../../tax.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Map dated VAT rates into the filing bands and identify former rates.

## Legal basis

**Scope** 2026

[Czech VAT Act 235/2004 Sb.](https://www.zakonyprolidi.cz/cs/2004-235) · [§ 47](https://www.zakonyprolidi.cz/cs/2004-235#p47), [GFŘ on rates from 2024](https://financnisprava.gov.cz/assets/cs/prilohy/d-seznam-dani/Informace_GFR_ke_zmenam_sazeb_DPH_od_1_1_2024.pdf), [DPHKH1, dan2 and dan3](https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHKH1). [classifyRate](../../../../../support/tax/countries/cz/vat/rates.go#L35) distinguishes 21% and 12% and warns about former 15% and 10% rates after the change. The original taxable event determines whether a historical rate is appropriate.

The [2015 rate notice](https://financnisprava.gov.cz/assets/cs/prilohy/d-seznam-dani/Informace-GFR-k-uplatneni-sazeb-DPH-od-1-1-2015.pdf#page=1) confirms the 21% and 15% bands and the introduction of 10%. The 2024 change replaced both reduced rates with 12%. DPHKH1 assigns current 12% and corrected historical 15% to band 2 and corrected historical 10% to band 3. The mapping agrees for these supplied rates. The caller must establish the product classification and correction history separately. The warning on a 2026 row carrying 15% cannot authorize a new sale at that rate.

## Current implementation

[classifyRate](../../../../../support/tax/countries/cz/vat/rates.go#L35), [bandAttrs](../../../../../support/tax/countries/cz/vat/epo_xml.go#L99)

## Formula and rounding

Use GOBL standard and reduced rates on the date and a second reduced band from 2015 through 2023. After 2023 retain former reduced bands with a warning. Nonpositive rates have no taxable band.

## Expected calculation and worked example

A 2026 document with a 21% row and a 12% row puts them in the standard and first reduced bands respectively.

## Edge cases

Check a correction retaining the historical 10% rate after 2023.

## Tests

[Scenario review](../../../vat-audit.md#register-coverage) · 24 December 2026

Related scenarios: [test](../../../../../support/tax/countries/cz/vat/rates_test.go#L9).

**Direct Go check on 23 December 2026** · Issues accepted 21% and 15% in 2013 and 2014, also 10% in 2015 and 2023, then 21% and 12% in 2024 and 2026. The 2026 correction probes used a base of −10,000. The A.4 tax attributes for 21%, 12%, 15% and 10% were respectively dan1 = −2,100, dan2 = −1,200, dan2 = −1,500 and dan3 = −1,000. All four passed the [local DPHKH1 schema](../../../../../tests/feature/testdata/epo/dphkh1.xsd#L1).
