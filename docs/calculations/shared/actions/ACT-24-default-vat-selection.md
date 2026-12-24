# ACT-24 · Default VAT selection

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Choose a valid default rate for new documents.

## Legal basis

**Scope** Czech transactions, December 2026

[VAT Act § 47(1–4)](https://www.zakonyprolidi.cz/cs/2004-235#p47) sets the standard rate at 21% and the reduced rate at 12%. The first entry therefore gives the ordinary standard rate for a current Czech sale. The settings menu also permits zero. Choosing zero requires a separate legal basis for the transaction. Menu order and the six-place input limit are application choices.

## Current implementation

[defaultVatRate](../../../../actions/settings.go#L86), [SaveDocumentSettings](../../../../actions/document_settings_save.go#L55)

## Formula and rounding

Default to the first current country VAT rate or zero. Settings add zero to the available rates and require membership in that list when country rates exist. Otherwise allow 0–100 inclusive. Reject percentage scales above six places.

## Expected calculation and worked example

With current rates 21 and 12 in that order, the default is 21 and zero is also selectable.

## Edge cases

With no country rates, 101 is outside the allowed range.

## Tests

See [settings](../../../../tests/feature/settings_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
