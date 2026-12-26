# DE-31 · Federal invoice routing

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Verified

**Last verified** 27 December 2026 for the stated scope

**Code reviewed** 27 December 2026

## Purpose

Check a German issuer’s XRechnung before the seller uploads it to the federal recipient’s platform. Select the federal option on the contact only for covered contracts.

## Legal basis

[ERechV § 4](https://www.gesetze-im-internet.de/erechv/__4.html) provides for XRechnung or another conformant model and requires registered transmission through a federal administrative portal. [ERechV § 5](https://www.gesetze-im-internet.de/erechv/__5.html) requires a Leitweg-ID, bank details, payment terms and seller email or De-Mail address. Include supplier and order numbers when supplied at commissioning. The Organleihe exceptions in § 4(5) and § 5(3) fall outside this workflow.

The [federal FAQ](https://e-rechnung-bund.de/faq/) distinguishes prefixes 991 and 992 for OZG-RE and 993 for a separate receiving system. [KoSIT Leitweg-ID 2.0.2 §§ 2.2–2.4](https://xeinkauf.de/app/uploads/2022/11/Leitweg-ID-Formatspezifikation-v2-0-2-1.pdf#page=8) specifies the format and check digits.

## Current implementation

[Contact settings](../../../../../actions/contact_forms.go) · [Contact changes](../../../../../actions/contact_changes.go) · [Merging contacts](../../../../../actions/contact_merges.go) · [Export](../../../../../actions/invoice_exports.go) · [Delivery](../../../../../actions/invoice_delivery_policy.go)

## Formula and rounding

The current contact’s federal flag enables the checks for German issuers. Use the invoice order field for BT-10. The first component starts with 991, 992 or 993. It may include a two-digit district code followed optionally by a municipal code of 3, 4 or 7 digits. This gives first component lengths of 3, 5, 8, 9 or 12 digits. An optional hyphen and 1–30 ASCII letters or digits can follow. End with a hyphen and two check digits. Remove separators from the first two components, convert letters case-insensitively to 10 through 35, append 00 and take the remainder modulo 97. Subtract the remainder from 98, preserving a leading zero. All operations use integers. There is no monetary rounding or date threshold.

## Expected calculation and worked example

For 991-12345, 9911234500 divided by 97 leaves 25. The check digits are 73. The export carries 991-12345-73, the seller email, the transfer IBAN and the due date. Changing 73 to 74 blocks export. Moving the first hyphen to produce 9911-2345-73 preserves the check digits but makes the first component invalid.

## Edge cases

Merging duplicates keeps the federal requirements of either contact. PDF consent stays with the retained address. The check cannot confirm assignment. Verify the identifier and transmission channel with the authority. The supported subset covers standard invoices payable by bank transfer. Mark any separately required supplier or order number on the contact to block export until you can use a workflow supporting those fields. Ordinary buyers retain [DE-07](DE-07-xrechnung-buyer-reference.md).

Made & Paid supports XRechnung download for this workflow. For 991 and 992 routes, [OZG-RE email submission](DE-32-ozg-re-email.md) is also available when configured. Check the portal response separately. Direct invoice email, including reminders with invoice links, is disabled for federal recipients. Estimates and proformas remain available. The app does not register senders or establish acceptance.

## Tests

[Email and reminder restrictions](../../../../../tests/feature/german_delivery_test.go) · [Merging duplicates](../../../../../tests/feature/contact_merges_test.go) · [Routing, exported fields, rejected formats and ordinary buyer scenarios](../../../../../tests/feature/einvoices_test.go)
