# TAX-14 · Insurance month counts

[Register](../../../README.md) · [Czechia / income tax](../../../tax.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 · [Income tax audit](../../../income-tax-audit.md)

## Purpose

Determine which activity months contribute to each insurance minimum.

## Legal basis

**Scope** 2025–27, with the supplied eligibility and payment data

[Pension Insurance Act § 10](https://www.zakonyprolidi.cz/cs/1995-155#p10) and [HI § 3a(3–4)](https://www.zakonyprolidi.cz/cs/1992-592#p3a) distinguish social and health exceptions. [VZP sickness guidance](https://www.vzp.cz/o-nas/nejcasteji-resite/otazka/musim-jako-osvc-platit-zalohy-na-pojistne-kdyz-jsem-nemocny?topicid=13866) explains when full-month sickness reduces the annual minimum.

## Current implementation

[Month selection](../../../../../support/tax/countries/cz/incometax/insurance.go#L13) · [Form](../../../../../resources/js/features/countries/cz/income-tax/components/advances-form.tsx#L349)

## Formula and rounding

Exclude inactive months from both minima. Exclude qualifying insured leave from social months. Count active months for health unless the user clears the health minimum. Secondary social activity does not itself remove the health minimum. For the pension discount, count worked months including qualifying leave.

## Expected calculation and worked example

With zero 2026 profit, mark February as insured leave and clear its health minimum for certified incapacity with full-month benefit entitlement. Eleven months give social 55,051 and health 36,358 instead of 60,056 and 39,664.

## Edge cases

Review saved secondary months. Without an explicit health election, the minimum applies. The advance waiver is a separate form choice.

## Tests

[Direct calculation](../../../../../support/tax/countries/cz/incometax/income_scenarios_test.go#L53) · [HTTP workflow](../../../../../tests/feature/income_estimate_test.go#L48)
