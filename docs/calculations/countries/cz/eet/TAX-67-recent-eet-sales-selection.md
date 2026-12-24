# TAX-67 · Recent EET sales selection

[Register](../../../README.md) · [Czechia / eet](../../../tax.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show up to five recent fiscal records for one company.

## Legal basis

**Scope** EET 2.0, published for 2027

The [EET 2.0 reporting obligation](https://www.zakonyprolidi.cz/cs/2026-180#p17) concerns the transaction data submitted. The five-row display is a product choice and never establishes that all sales have been submitted.

## Current implementation

[eet.go](../../../../../actions/eet.go#L143)

## Formula and rounding

Join records to their invoices and restrict them to the selected account. Sort by sale time descending, then sale ID descending, and return at most five. The paginated history uses the same ordering without this five-row limit.

## Expected calculation and worked example

For six matching records with identical sale times and IDs 2 through 7, the recent list contains 7, 6, 5, 4 and 3.

## Edge cases

Records from another company must never displace one of the five. The query has no recorded-only status filter.

## Tests

See [eet_test.go](../../../../../tests/feature/eet_test.go#L182) for related scenarios. The worked example and edge case are independent checks.
