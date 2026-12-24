# WEB-66 · Port and code constraints

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Keep connection and filing fields within their input limits.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Edit.tsx:130](../../../../resources/js/pages/SmtpSettings/Edit.tsx#L130), [Edit.tsx:33](../../../../resources/js/pages/EetSettings/Edit.tsx#L33), [filing-profile-form.tsx:111](../../../../resources/js/features/vat-filings/components/filing-profile-form.tsx#L111), [supply-code.tsx:24](../../../../resources/js/features/vat-reporting/components/supply-code.tsx#L24), [eet-sales-table.tsx:19](../../../../resources/js/features/fiscalization/eet/components/eet-sales-table.tsx#L19)

## Formula and rounding

SMTP port input allows 1–65,535 and maps empty to zero. Register input allows 20 characters. The filing profile reverse charge code and supply code each allow three characters. Tax office branch and activity codes allow four and six digits respectively. EET table shortens text over eight characters with an ellipsis.

## Expected calculation and worked example

An SMTP port of 65,535 is in range. Clearing the field sets the value to zero.

## Edge cases

Try port 65,536 and an EET value longer than eight characters.

## Tests

Related workflow: [email-settings.spec.ts](../../../../tests/e2e/tests/email-settings.spec.ts). Coverage of the exact example and boundary above has not been established.
