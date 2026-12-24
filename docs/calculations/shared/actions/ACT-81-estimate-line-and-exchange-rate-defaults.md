# ACT-81 · Estimate line and exchange rate defaults

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `8e85d69`

## Purpose

Choose starting values for a fresh estimate, a copy or an estimate attached to a deal.

## Legal basis

The editor prefill is a product choice. The issuer settings determine the initial VAT choice.

## Current implementation

[estimate_prefills.go](../../../../actions/estimate_prefills.go)

## Formula and rounding

Begin with one unit and the configured unit name. Only a VAT payer receives the configured default VAT percentage on this line. Start with the settings currency and initial rate. A deal supplies its currency and exchange rate only when no source estimate was supplied.

## Expected calculation and worked example

When the settings use CZK and the selected deal uses EUR at 25, a fresh estimate starts with EUR at 25. Copying an estimate in USD at 23 and linking the same deal keeps USD at 23.

## Edge cases

Copying resets the issue date to today, clears numbering, expiry and the old deal, and preserves existing lines. A copy with no lines falls back to the initial line. An explicit contact takes precedence over the deal contact.

## Tests

[estimates_test.go](../../../../tests/feature/estimates_test.go) · [deals_test.go](../../../../tests/feature/deals_test.go) · [api_estimates_test.go](../../../../tests/feature/api_estimates_test.go)

The workflows exercise settings, copied lines, deal linkage and explicit VAT. The combined copy and deal example follows the two branches by inspection.
