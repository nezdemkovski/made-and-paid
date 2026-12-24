# WEB-29 · Turnover threshold controls

[Register](../../../README.md) · [Czechia / vat](../../../frontend.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026 · [Scenario corrections](../../../reviews.md#scenario-corrections)

## Purpose

Check whether a threshold fits the browser’s input constraints.

## Legal basis

[VAT Act § 6](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p6) and [GFŘ section 1.1.2](https://financnisprava.gov.cz/assets/cs/prilohy/d-seznam-dani/11977_25_Informace_ke_zmenam_v_platcovstv2025.pdf#page=3) set thresholds of 2,000,000 and 2,536,500 CZK for 2025–26. The statutory test is strict exceedance.

## Current implementation

[Adjustment availability](../../../../../actions/report_turnover.go) · [Report fields](../../../../../actions/reports.go) · [Report contract](../../../../../resources/js/types/reports.ts) · [Threshold list](../../../../../resources/js/pages/Reports/VatThreshold.tsx) · [Turnover summary](../../../../../resources/js/features/vat-threshold/components/turnover-box.tsx)

[turnover-box.tsx:26](../../../../../resources/js/features/vat-threshold/components/turnover-box.tsx#L26), [turnover-box.tsx:62](../../../../../resources/js/features/vat-threshold/components/turnover-box.tsx#L62), [Settings.tsx:58](../../../../../resources/js/pages/Reports/Settings.tsx#L58), [save validation](../../../../../resources/js/features/settings/components/settings-form.tsx#L122), [vat-turnover-widget.tsx:34](../../../../../resources/js/features/vat-threshold/components/vat-turnover-widget.tsx#L34) · [reports.go](../../../../../actions/reports.go) · [2026_12_24_000001_correct_vat_reporting.go](../../../../../database/migrations/2026_12_24_000001_correct_vat_reporting.go) · [Settings.tsx](../../../../../resources/js/pages/Reports/Settings.tsx)

Only show the adjustment link and editor if the server marks the adjustment available. It uses the same year range as save validation and enables the editor only on the current-period list.

The first threshold input steps by 1,000 CZK.

## Formula and rounding

The default second threshold is 2,536,500. Its input accepts whole crowns. The progress gauge caps the first threshold at 100%. Settings are editable and do not determine a registration date.

## Expected calculation and worked example

2,536,100 is 400 below the second default. Entering 2,536,500 passes validation and survives reload.

## Edge cases

The migration changes the database default. A saved 2,536,000 may be an intentional override, so existing settings require review.

## Tests

[cash_records_test.go](../../../../../tests/feature/cash_records_test.go) · [reports_test.go](../../../../../tests/feature/reports_test.go) · [reports.spec.ts](../../../../../tests/e2e/tests/reports.spec.ts)
