# SUP-03 · Pricing regime fallback

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against `c569ad6` · [Refactor review](../../reviews.md#financial-calculation-refactor--24-december-2026)

## Purpose

Resolve document pricing and local currency from the intended jurisdiction.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[gobl.go](../../../../support/documents/gobl.go#L234), [calculate.go](../../../../support/documents/calculate.go#L54)

## Formula and rounding

Use the explicit regime or the supplier country in uppercase. Without a registered module, pricing clears the GOBL regime and supplier tax ID. The original country still selects the local currency for conversion.

## Expected calculation and worked example

An explicit cz regime and a DE supplier address select CZ and CZK for local totals.

## Edge cases

Check pricing when the issuer has a known currency but no registered module.

## Tests

Related scenarios: [test](../../../../support/documents/bridge_test.go#L135).
