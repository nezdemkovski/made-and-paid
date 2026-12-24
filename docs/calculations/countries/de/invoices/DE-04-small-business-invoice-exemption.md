# DE-04 · Small business invoice exemption

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026

## Purpose

Present the exemption on a 2026 domestic supply already classified by the seller under § 19.

## Legal basis

[UStG § 19(1)](https://www.gesetze-im-internet.de/ustg_1980/__19.html) exempts qualifying supplies. [UStDV § 34a no. 5 and final sentence](https://www.gesetze-im-internet.de/ustdv_1980/__34a.html) requires the consideration and a reference to the small-business exemption, and allows an ordinary invoice. The verified scope is the amount and exemption statement on the illustrated domestic service.

## Current implementation

[documents.go](../../../../../actions/documents.go) · [gobl.go](../../../../../support/documents/gobl.go) · [texts.go](../../../../../support/documents/texts.go) · [page.go](../../../../../support/documents/page.go) · [xinvoice.go](../../../../../support/tax/countries/de/xinvoice/xinvoice.go)

## Formula and rounding

Use the stored small-business flag to select the exemption wording in the document language. Include the statement alongside the supplier VAT ID when present. Structured export adds an exempt VAT category to lines without an existing VAT category and supplies the exemption reason. GOBL computes the monetary totals at currency precision.

## Expected calculation and worked example

Ten consulting units at €180 give €1,800 consideration, no VAT charged and €1,800 payable without other adjustments. The structured output uses exemption category E and includes the § 19 explanation.

## Edge cases

An existing line tax category is preserved. The statement does not determine eligibility, which remains the responsibility described in [DE-03](DE-03-small-business-status-selection.md). Changing the interface language does not change the supplier's jurisdiction.

## Tests

[page_test.go](../../../../../support/documents/page_test.go) · [germany_test.go](../../../../../support/documents/germany_test.go) · [xinvoice_test.go](../../../../../support/tax/countries/de/xinvoice/xinvoice_test.go) · [einvoices_test.go](../../../../../tests/feature/einvoices_test.go)
