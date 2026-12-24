# TAX-20 · Income tax advance entry

[Register](../../../README.md) · [Czechia / income tax](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 · [Income tax audit](../../../income-tax-audit.md)

## Purpose

Record tax paid in the months relevant to the selected regime.

## Legal basis

**Scope** 2025–27, with the supplied eligibility and payment data

[ITA § 38a](https://www.zakonyprolidi.cz/cs/1992-586#p38a) describes ordinary advance periods. [§ 38lk](https://www.zakonyprolidi.cz/cs/1992-586#p38lk) uses monthly periods for the flat regime.

## Current implementation

[Allowed months](../../../../../actions/taxes.go#L190) · [Save](../../../../../actions/taxes.go#L251) · [Form](../../../../../resources/js/features/countries/cz/income-tax/components/advances-form.tsx#L304)

## Formula and rounding

The same month list controls the UI and save action. Permit all twelve months under flat tax. For ordinary income tax use the configured March, June, September and December slots. Other ordinary entries are zeroed.

## Expected calculation and worked example

The first-band income tax portion of 100 paid in April 2025 survives saving. For an April entrant with nine months due and no other payments the annual shortfall is 800.

## Edge cases

Recording payments does not determine the ordinary advance obligation or the authority’s allocation of a shared payment. Flat payments may fall outside the months for which tax is due.

## Tests

[Direct calculation](../../../../../support/tax/countries/cz/incometax/income_scenarios_test.go#L75) · [HTTP workflow](../../../../../tests/feature/income_estimate_test.go#L41)
