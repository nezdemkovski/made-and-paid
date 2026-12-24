# WEB-41 · Dashboard widget availability

[Register](../../README.md) · [Shared / browser](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Limit default content to usable panels and links.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[registry.ts:31](../../../../resources/js/features/dashboard/lib/registry.ts#L31), [Dashboard.tsx:37](../../../../resources/js/pages/Dashboard.tsx#L37), [widget-gallery.tsx:76](../../../../resources/js/features/dashboard/components/widget-gallery.tsx#L76), [latest-invoices-panel.tsx:49](../../../../resources/js/features/dashboard/components/latest-invoices-panel.tsx#L49)

## Formula and rounding

Default layouts hide eligible empty arrays. Exclude quick links with no visible targets. Show available choices before added ones and put charts last within each group. Small latest-invoice panels show the first three.

## Expected calculation and worked example

A small recent-invoices widget with five invoices shows the first three.

## Edge cases

Check quick links when all targets are hidden by permissions.

## Tests

Related scenarios: [test](../../../../tests/e2e/tests/dashboard-links.spec.ts#L6).
