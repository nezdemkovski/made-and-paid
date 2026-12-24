# SUP-61 · Payment QR module runs

[Register](../../README.md) · [Shared / services](../../support.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 · [Review history](../../reviews.md#expression-review-and-corrections-on-24-december-2026)

## Purpose

Draw the encoded payment matrix as horizontal SVG strokes.

## Legal basis

Not applicable. This is a rendering decision.

## Current implementation

[Payment code](../../../../support/documents/qr.go) · [Path builder](../../../../support/documents/qr_path.go)

## Formula and rounding

Center each stroke at the zero-based row index plus 0.5. Start at the first dark column and draw one unit per contiguous dark cell. Move across gaps without drawing.

## Expected calculation and worked example

Dark columns 0, 1 and 3 on the first row give `M0 0.5h2m1 0h1`.

## Edge cases

An empty row contributes no stroke. The following row keeps its original vertical position.

## Tests

[Four-row matrix with gaps and a trailing run](../../../../support/documents/qr_path_test.go)
