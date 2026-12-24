# MOD-07 · Czech tax amount storage

[Register](../../../README.md) · [Czechia / eet](../../../backend.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Identify amounts that exceed a fixed two-place tax column.

## Legal basis

**Scope** Database precision and the published 2027 EET interface

[EET interface 1.2b § 3.3.3.12](https://eet.gov.cz/assets/cs/cmsmedia/pro-vyvojare/EET_popis_rozhrani_v1.2b_EN.pdf#page=25) limits the absolute transmitted amount to 99,999,999.99 CZK. The database can store 100,000,000.00 and larger amounts. The scale matches two decimal places, but the storage type alone cannot enforce the EET range. The same database precision on unrelated tax fields is a storage choice.

## Current implementation

[Tax columns](../../../../../database/migrations/schema_taxes.go#L15), [EET](../../../../../database/migrations/schema_taxes.go#L125), [money columns](../../../../../database/migrations/schema_money.go#L9)

## Formula and rounding

Czech turnover thresholds, employment social base and recorded EET totals use numeric(14,2). This differs from the unrestricted numeric type used for invoice totals. Check the downstream range when amounts cross these boundaries.

## Expected calculation and worked example

999,999,999,999.99 uses all 14 available digits.

## Edge cases

A trillion crowns exceeds the integer capacity.

## Tests

Related workflow: [eet_test.go](../../../../../tests/feature/eet_test.go). Coverage of the exact example and boundary above has not been established.
