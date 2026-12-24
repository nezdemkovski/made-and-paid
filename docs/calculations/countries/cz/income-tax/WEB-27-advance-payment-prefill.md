# WEB-27 · Advance payment prefill

[Register](../../../README.md) · [Czechia / income tax](../../../frontend.md)

**Verification status** Verified

**Last verified** 24 December 2026, within the scope below

**Code reviewed** 24 December 2026 · [Income tax audit](../../../income-tax-audit.md)

## Purpose

Apply the applicable social and health defaults to active months.

## Legal basis

**Scope** 2026–27 advance suggestions

[ČSSZ social schedule](https://www.cssz.gov.cz/web/cz/osvc-v-kostce) changes in July 2026. [HI § 7(2)](https://www.zakonyprolidi.cz/cs/1992-592#p7) addresses full-month incapacity and [HI § 8(3)](https://www.zakonyprolidi.cz/cs/1992-592#p8) covers the health advance exemption from 2026.

## Current implementation

[Browser contract](../../../../../resources/js/features/countries/cz/income-tax/lib/taxes.ts)

[Monthly amounts](../../../../../support/tax/countries/cz/social_prefill.go) · [Health waiver policy](../../../../../support/tax/countries/cz/records.go) · [Schedule](../../../../../resources/js/features/countries/cz/income-tax/components/advances-form.tsx#L93) · [Prefill](../../../../../resources/js/features/countries/cz/income-tax/components/advances-form.tsx#L250)

The server returns the health prefill for both states of the minimum checkbox. A null value disables prefill for that state and hides the manual waiver control. The editor uses the current checkbox values, including unsaved edits.

## Formula and rounding

For active ordinary-regime months from the selected start, use the last applicable social step or an override. Preserve social entries on qualifying insured leave. Preserve health entries when the waiver is selected or, from 2026, the health minimum is switched off. Flat-regime amounts are entered separately.

## Expected calculation and worked example

In July 2026 the ordinary social amount is 5,005. With a health advance waiver, a blank health payment stays blank instead of becoming 3,306. A previously recorded payment is preserved.

## Edge cases

Waiving the advance does not by itself remove the annual minimum. Changing a flag after entering payments never reverses them.

## Tests

[Playwright payment form](../../../../../tests/e2e/tests/taxes.spec.ts#L53)
