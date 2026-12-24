# SUP-43 · ISDOC currency and total selection

[Register](../../../README.md) · [Czechia / isdoc](../../../support.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Choose the imported document’s currency and authoritative monetary fields.

## Legal basis

**Scope** ISDOC 6.0.2

[ISDOC §§ 4.1.2–4 and A.6](https://isdoc.cz/6.0.2/doc/isdoc.html) require different local and foreign currencies, paired foreign amounts and domestic rates of one. A gross total of 121 and a deposit of 61 leave 60 payable. Importing 121 as gross is correct. Substituting 60 when gross is absent loses the deposit. Defaults for missing currency or reference units are recovery policies.

See [TAX-42](TAX-42-isdoc-exchange-rate-units.md).

**Review on 23 December 2026** · [The XSD](https://isdoc.cz/6.0.2/doc-en/isdoc-invoice-6_0_2_xsd) requires the local gross total. Section 4.1.2 requires the corresponding foreign amount when a foreign currency is present. A direct round trip of a schema-valid CZK invoice with 1,210 gross, 210 VAT and 1,068.99 payable imported 1,210 and 210. A second schema-valid export at 25 CZK/EUR imported EUR 1,210, VAT 210 and rate 25 from the foreign fields. This agrees with the amounts the importer is intended to capture. The missing-gross fallback is lossy recovery of an incomplete document, with no equivalent guarantee in the standard.

## Current implementation

[parse.go](../../../../../support/tax/countries/cz/isdoc/parse.go#L101)

## Formula and rounding

Import defaults to CZK and rate 1. A foreign code replaces currency, total and VAT with foreign fields. Prefer gross over payable even when gross is explicitly zero. Missing foreign conversion starts at zero. Missing or nonpositive reference units default to one.

## Expected calculation and worked example

A EUR document with foreign gross 121 and foreign payable 60 imports total 121 in EUR.

## Edge cases

Check that an explicitly supplied zero gross takes precedence over a nonzero payable.

## Tests

[Scenario review](../../../document-audit.md#isdoc-602-protocol-review) · 24 December 2026

Related scenarios: [test](../../../../../support/tax/countries/cz/isdoc/parse_test.go#L112).
