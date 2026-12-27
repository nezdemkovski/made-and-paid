# REP-41 · Pipeline stage value

[Register](../../README.md) · [Shared / reports](../../reports.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Show the combined value of open opportunities in one stage.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[DealBoardOf](../../../../actions/deals.go#L268)

## Formula and rounding

Stage total sums amount_local for open deals in the selected pipeline. An empty sum is zero.

## Expected calculation and worked example

Open deals of 1,000 and 600 plus a closed deal of 900 in the same stage produce a stage total of 1,600.

## Edge cases

Check the same stage label in another pipeline and an empty stage.

## Tests

[Stage totals](../../../../tests/feature/deals_test.go#L475) cover two priced deals, an unpriced deal, a closed deal and an empty stage in CZK, EUR, USD and JPY.
