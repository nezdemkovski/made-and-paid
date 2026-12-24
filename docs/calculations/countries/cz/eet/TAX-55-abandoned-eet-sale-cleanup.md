# TAX-55 · Abandoned EET sale cleanup

[Register](../../../README.md) · [Czechia / eet](../../../tax.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Count and remove stale pending records after EET settings disappear.

## Legal basis

**Scope** EET 2.0, published for 2027

[§ 20](https://www.zakonyprolidi.cz/cs/2026-180#p20) sets a transmission deadline after timeout. It gives no one-month deletion rule.

[PurgeAbandonedEetSales](../../../../../actions/eet.go#L212) removes pending or certificate-blocked rows without company EET settings when last updated strictly before now minus one calendar month. Equality survives. Confirm unresolved production obligations before relying on cleanup. Retention requirements remain open.

## Current implementation

[PurgeAbandonedEetSales](../../../../../actions/eet.go#L212)

## Formula and rounding

Without EET settings, delete pending or certificate-waiting records last updated strictly before the cutoff and return the deletion count. Go’s AddDate subtracts one calendar month and normalizes nonexistent days forward. On 31 March 2026 the cutoff is 3 March 2026 at the same local time, because February has 28 days.

## Expected calculation and worked example

On 15 June at noon without settings, pending rows updated on 14 May and 16 May leave one deletion and one retained row.

## Edge cases

Check an update exactly one calendar month before cleanup.

## Tests

Related workflow: [eet_test.go](../../../../../tests/feature/eet_test.go#L495). The scenario checks the cleanup of sales left unsent after EET is switched off.
