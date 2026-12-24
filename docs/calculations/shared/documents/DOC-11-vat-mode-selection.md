# DOC-11 · VAT mode selection

[Register](../../README.md) · [Shared / documents](../../documents.md)

**Verification status** Verified

**Last verified** 24 December 2026 for the stated scope

**Code reviewed** 24 December 2026

## Purpose

Apply the correct pricing mode to the document being built.

## Legal basis

**Scope** Czech transactions, December 2026

[VAT Act § 92a(1–3, 5–6)](https://www.zakonyprolidi.cz/cs/2004-235#p92a) places qualifying domestic reverse charge on the recipient and excludes a recipient acting outside taxable business. A valid case at CZK 100 net leaves 100 payable to the supplier. [§ 29(2)(c)](https://www.zakonyprolidi.cz/cs/2004-235#p29) requires the customer-liability wording, which the [printed page](../../../../support/documents/page.go#L278) takes from the [Czech translation](../../../../lang/cs.json#L68). For domestic issuance the app requires the recipient VAT identifier under [§ 29](https://www.zakonyprolidi.cz/cs/2004-235#p29). An identifier alone cannot prove payer status, business use or whether the transaction qualifies for this procedure.

## Current implementation

[invoice_build.go:117](../../../../actions/invoice_build.go#L117), [gobl.go:217](../../../../support/documents/gobl.go#L217).

## Formula and rounding

Use the supplier VAT setting and requested reverse-charge mode. Reject a Czech domestic reverse-charge invoice issued without the buyer VAT number. Drafts remain editable. A reverse-charge line has a special tax key and no supplier percentage. Issuance rejects an explicit exemption combined with reverse charge. Verification covers the arithmetic and required identifier given a valid reverse-charge election.

## Expected calculation and worked example

CZK 100 net at 21% gives CZK 121 normally. A domestic reverse-charge request without the VAT ID returns CONTACT_VAT_ID_INVALID. The identified customer case gives 100 payable.

## Edge cases

A correctly formatted VAT identifier may belong to a person acting privately. The operator must verify eligibility.

## Tests

[document_amounts_regression_test.go:43](../../../../tests/feature/document_amounts_regression_test.go#L43), [mcp_documents_write_test.go:129](../../../../tests/feature/mcp_documents_write_test.go#L129).

[Mutually exclusive tax modes](../../../../tests/feature/document_amounts_regression_test.go#L127).
