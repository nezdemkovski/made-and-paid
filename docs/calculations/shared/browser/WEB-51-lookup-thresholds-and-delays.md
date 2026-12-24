# WEB-51 · Lookup thresholds and delays

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Wait for enough text before searching.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[Bank suggestions](../../../../resources/js/features/bank-lookup/components/bank-suggestion.tsx#L25), [pairing candidates](../../../../resources/js/features/bank/components/pairing-candidates.tsx#L23), [lookup debounce](../../../../resources/js/lib/lookups.ts#L65), [use-quick-search.ts:8](../../../../resources/js/features/search/lib/use-quick-search.ts#L8), [command-palette.tsx:157](../../../../resources/js/features/navigation/components/command-palette.tsx#L157), [Index.tsx:59](../../../../resources/js/pages/Search/Index.tsx#L59), [registry-lookup.tsx:74](../../../../resources/js/features/company-registry/components/registry-lookup.tsx#L74), [subject-fields.tsx:80](../../../../resources/js/features/subjects/components/subject-fields.tsx#L80), [Index.tsx:178](../../../../resources/js/pages/ContactOverview/Index.tsx#L178)

## Formula and rounding

Quick search needs two trimmed characters and waits 200 ms. Registry suggestions need two characters and duplicate registration checks six, both after 400 ms. Contact lookup waits 300 ms. Quick results require a nonempty invoice, quote, expense or contact group.

The [debounce hook](../../../../resources/js/lib/use-debounced.ts#L4) starts with the supplied value. A supported, prefilled bank account triggers an immediate lookup after mounting. The pairing list also queries immediately with an empty search string. Subsequent changes wait 300 ms for bank details and 200 ms for pairing candidates while the workspace is active. Blank trimmed accounts skip the bank lookup. A result for a different account stays hidden.

## Expected calculation and worked example

Typing “AB” meets the quick-search threshold and starts a 200 ms delay. One trimmed character does not.

## Edge cases

Delete a character before the timer expires.

## Tests

Related workflow: [search.spec.ts](../../../../tests/e2e/tests/search.spec.ts). Coverage of the exact example and boundary above has not been established.
