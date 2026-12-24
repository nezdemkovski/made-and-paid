# WEB-30 · Number series builder

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Turn simple numbering choices into a reusable format.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[format.ts:22](../../../../resources/js/features/numbering/lib/format.ts#L22), [format.ts:34](../../../../resources/js/features/numbering/lib/format.ts#L34), [series-editor.tsx:178](../../../../resources/js/features/numbering/components/series-editor.tsx#L178), [Index.tsx:17](../../../../resources/js/pages/NumberSeries/Index.tsx#L17)

## Formula and rounding

Construct a series from optional full or short year, month and two to six sequence digits at either end. Parse by enumerating combinations with or without hyphens, retaining the shortest matching uppercase alphanumeric or hyphen prefix. Group series in supplied type order.

## Expected calculation and worked example

Prefix INV-, full year, month and three trailing digits with hyphens produce INV-#yyyy#-#mm#-#ddd#.

## Edge cases

Try a lowercase prefix when parsing a simple format.

## Tests

Related scenarios: [test](../../../../tests/e2e/tests/numbering.spec.ts#L15).
