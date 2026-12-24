# UI-204 · Keyboard shortcut sequence timeout

[Register](../../README.md) · [Browser and templates](../../frontend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 at `8e85d69`

## Purpose

Limit how long the interface waits for the second key in a navigation or creation shortcut.

## Legal basis

This is a product rule for the user interface.

## Current implementation

[Shortcut registration](../../../../resources/js/features/navigation/lib/use-shortcuts.ts#L18) · [Workspace shortcuts](../../../../resources/js/layouts/app-layout.tsx#L232)

## Formula and rounding

Filter navigation and creation targets by access before registration. Configure the hotkey library with a 1,500 ms timeout for sequences. Single-key actions use the reset option.

## Expected calculation and worked example

With access to invoices, J followed by F after 500 ms completes the sequence. A gap of 2,000 ms exceeds the configured timeout.

## Edge cases

The timeout applies to partial sequences. The library handles key events and timer scheduling. The configured delay does not guarantee an exact repaint time.

## Tests

[Navigation shortcuts](../../../../tests/e2e/tests/navigation.spec.ts#L268) checks two-key actions and prefix cancellation. It does not time the timeout boundary.
