# ACT-12 · Contact preview limits

[Register](../../README.md) · [Shared / actions](../../actions.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Indicate when activity extends beyond the preview.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[EventsOf](../../../../actions/events.go#L78), [MoreContactEvents](../../../../actions/events.go#L90), [feeds](../../../../actions/feeds.go#L87)

## Formula and rounding

Contact activity previews show six visible events. More than six sets the overflow flag. Document activity previews cap at 50 events and event and task feeds at 15 each.

## Expected calculation and worked example

Seven visible events show six and set overflow.

## Edge cases

Exactly six events fit without overflow.

## Tests

[Contact event paging](../../../../tests/feature/contact_merges_test.go#L87) asserts six visible preview entries, an overflow flag and a page size of 15. The document limit comes from the query.
