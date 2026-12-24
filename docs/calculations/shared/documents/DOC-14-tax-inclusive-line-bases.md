# DOC-14 · Tax-inclusive line bases

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Recover net amounts from the full gross line.

## Legal basis

**Scope** Czech transactions, December 2026

For ordinary Czech gross prices without a payment adjustment, [VAT Act § 37(b)](https://www.zakonyprolidi.cz/cs/2004-235#p37) subtracts gross divided by 1.21 or 1.12 from gross to obtain VAT. The quotient is the net base. CZK 350 / 1.21 gives 289.256… or 289.26 at two places, leaving 60.74 tax. CZK 112 / 1.12 gives 100. This check covers single-line base recovery. The unit display precision and reconciliation of individually rounded lines are separate.

## Current implementation

[NetLines](../../../../support/tax/documents/lines.go#L20)

## Formula and rounding

For tax-inclusive prices gross = R(entered line sum), base = R(gross / (1 + r)). Net price comes from a GOBL copy with included taxes removed. At 1,000 × 0.35 and 21%, base is 289.26 and net price is 0.2893.

R rounds to the result currency’s precision. R₀ rounds to a whole unit.

## Expected calculation and worked example

1,000 units at 0.35 gross and 21% VAT give 350.00 gross, 289.26 base and 0.2893 net unit price.

## Edge cases

Check that 0.14 gross at 12% gives 0.13 net in a two-place currency.

## Tests

[Scenario review](../../document-audit.md) · 24 December 2026

See [invalid invoice data during gross line copying](../../../../support/tax/documents/lines_test.go#L82).

Related scenarios: [test](../../../../support/tax/documents/lines_test.go#L25).
