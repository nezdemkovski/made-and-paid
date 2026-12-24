# DE-08 · Electronic delivery date and receiver

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Populate delivery details for the structured representation.

## Legal basis

[UStG § 14](https://www.gesetze-im-internet.de/ustg_1980/__14.html)(4) no. 6 concerns the actual time of supply. The fallback is a product assumption that needs confirmation when issuing.

## Current implementation

[xinvoice.go](../../../../../support/tax/countries/de/xinvoice/xinvoice.go) · [invoice_exports.go](../../../../../actions/invoice_exports.go)

## Formula and rounding

For a customer, use the operation date if present and the issue date otherwise. Copy the buyer name and addresses into the delivery party and omit the contact there. Calendar dates are used directly.

## Expected calculation and worked example

An invoice issued on 1 December 2026 for delivery on 30 November carries 20261130 in CII. Without a separate operation date it carries 20261201.

## Edge cases

A missing customer skips this step. If supply took place earlier, enter the actual date. A buyer address alone cannot establish the real delivery destination.

## Tests

[xinvoice_test.go](../../../../../support/tax/countries/de/xinvoice/xinvoice_test.go)
