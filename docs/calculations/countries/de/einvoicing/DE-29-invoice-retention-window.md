# DE-29 · Invoice retention window

[Register](../../../README.md) · [Germany](../../../de.md) · [Operating procedure](../../../../german-document-retention.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026

## Purpose

Set the earliest technical disposal date for ordinary German invoice evidence. The operator decides whether all applicable obligations have expired.

## Legal basis

[UStG § 14b(1)](https://www.gesetze-im-internet.de/ustg_1980/__14b.html) generally counts eight years from the end of the calendar year of issue. [AO § 147(3)–(4)](https://www.gesetze-im-internet.de/ao_1977/__147.html) distinguishes record classes and can extend the period while an assessment remains open. Check industry exceptions and the current law before disposal.

## Current implementation

[Archive and decision guards](../../../../../database/migrations/2026_12_24_000025_document_archive.go) · [Archive writer](../../../../../actions/document_archive.go)

## Formula and rounding

Use Berlin civil time. For a record captured in year Y the ordinary technical floor ends at the beginning of 1 January Y + 9. Also check the year of issue when supplied in snapshot metadata. A later capture therefore extends this minimum. A hold blocks disposal for the company. A release only removes the hold. A separate disposition decision in the deletion transaction must cover the selected record IDs. There is no automatic expiration. The owner ZIP includes retention.json even when no documents remain. Read the latest hold or release in ID order to determine the hold state. A disposal approval identifies an upper ID bound. Reconcile actual deletions to the operator’s independent receipt.

## Expected calculation and worked example

An invoice issued and archived on 31 December 2026 remains protected through 31 December 2034. On 1 January 2035 the guard can allow a reviewed disposal. A copy archived in 2027 remains protected through 2035.

## Edge cases

A tax audit, legal dispute or a record class subject to a longer period requires a hold. Assess all related documents together. The eight-year guard is deliberately conservative for late imports. Ordinary trash cleanup does not expire the archive.

## Tests

[Berlin boundary, early deletion, legal hold and release](../../../../../tests/feature/german_archive_test.go)
