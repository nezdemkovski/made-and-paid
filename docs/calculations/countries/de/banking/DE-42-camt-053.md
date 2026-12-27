# DE-42 · CAMT.053 booked entries and ambiguous references

[Register](../../../README.md) · [Germany](../../../de.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 27 December 2026

## Purpose

Preview and import account statement entries into a selected bank ledger.

## Legal basis

See [Bundesbank technical specifications](https://www.bundesbank.de/resource/blob/762808/9d5a8253401970b6b1a1a01d5f5f07c6/mL/anlage-technische-spezifikation-bbk-abruf-elektronischen-kontoinformationen-version-1-2-data.pdf). The importer handles a subset of statement messages.

## Current implementation

This parser change prepares the import workflow. Preview, persistence and matching for electronic statements follow in #83.

[Remittance and batch identity](../../../../../support/statements/camt.go) · [Parser](../../../../../support/statements/electronic.go) · [Pairing and import](../../../../../actions/bank_pairing.go) · [Preview](../../../../../resources/js/features/bank/components/statement-import.tsx) · [Format](../../../../../models/bank_movement.go) · [Browser format](../../../../../resources/js/types/bank.ts)

## Formula and rounding

When booked balances are present, require one opening OPBD and one closing CLBD in the account currency. The signed opening amount plus all signed entries must equal the signed closing amount. Files without either balance have no balance check. Available balances do not enter this calculation.

Retain [additional transaction information](https://www.iso20022.org/message/mdr/12666/download/111#page=192) in the note, including receipt numbers. Charges, interest, taxes and unsupported entry or transaction fields require manual review. Preserve the bank identifier even when these fields prevent matching.

Keep [ISO 20022 entry groups and batches](https://www.iso20022.org/message/mdr/12666/download/111#page=190) intact. Entry-level aggregate amount details, multiple groups, a batch marker or conflicting transaction amounts or directions require manual reconciliation even when only one transaction is visible. Check all [original amount types](https://www.iso20022.org/message/mdr/12666/download/111#page=196), including instructed and countervalue amounts. Preserve conflicting details in the note. Only an unambiguous single transaction can supply a counterparty or matching key. Keep the sole transaction’s bank identifier even when its amount or currency prevents matching. A single group with a batch marker can supply this identifier only when it declares exactly one transaction and contains exactly one detail. It still requires manual matching. This lets a corrected amount conflict with the original booking on replay.

Read a single statement in a camt.053.001 namespace. Require booked entries in account currency. Match the IBAN when configured. Credit is positive, debit negative. Use booking date, including the local calendar date in a timestamp. Reject excess precision. Keep one movement per entry. Prefer the account servicer reference for duplicate detection. Next use the [entry reference](https://www.iso20022.org/message/mdr/12666/download/111#page=175) in its own namespace. For an entry with one transaction, fall back to its TxId, [UETR](https://www.swift.com/payments/what-unique-end-end-transaction-reference-uetr) or [clearing system reference](https://www.iso20022.org/message/mdr/12666/download/111#page=195), in that order. Preserve supplemental references in the note without using them to match invoices. Skip empty IDs, `NONREF` and `NOTPROVIDED`. Without a usable ID, use a content fingerprint and occurrence index within the account and format.

## Expected calculation and worked example

Two EUR 100 batches on the same day without a bank identifier cover INV-1 and INV-2, then INV-1 and INV-4. Both are imported as separate movements. Repeating the first file adds none. Reusing the same servicer ID with a changed recipient or remittance causes a conflict.

A EUR 100 credit refers to INV-1 and INV-2 through `RfrdDocInf/Nb`. Even if `EndToEndId` names the only open EUR 100 invoice INV-3, it stays unpaid.

## Edge cases

For a single transaction keep the entry note, messages, transaction ID and end-to-end ID for replay comparison. A transaction ID never supplies an invoice pairing key. If the servicer reference stays the same and the transaction ID changes, the import stops for review.

Mixed structured and unstructured remittance goes to manual reconciliation even when one creditor reference is present. Both messages remain available in the movement note.

Only one structured block with one creditor reference and no other structured fields supplies a pairing key. Referred documents, additional structured information and unrecognized structured blocks require manual review. Preserve the document numbers and other remittance details in the movement note. Only when structured data is absent can one unstructured message supply a key. Only when both are absent can an end-to-end ID supply it. Repeated servicer IDs within one file or conflicts with earlier bookings fail preview and import under [BANK-06](../../../shared/banking/BANK-06-statement-import-counts.md).

If the entry or transaction supplies a bank code, require an ordinary credit transfer in the correct direction before matching. The supported subfamilies are [ESCT](https://hypovereinsbank.de/content/dam/hypovereinsbank/unternehmen/pdf/Downloadcenter/ZV-Reporting-DE.pdf#page=98), [XBCT and VCOM](https://www.nordea.com/en/doc/nordea-bank-transaction-codes-camt.053.001.02.pdf). Other codes, including RRTN returns, require manual review. Uncoded entries still undergo the reference, amount and reversal checks.

Reversals, [returned payments](https://www.iso20022.org/message/mdr/12666/download/111#page=234) and multi-transaction batches omit the pairing key. RtrInf alone indicates a return even without RvslInd. Keep the reason, original remittance and transaction identity for reconciliation. A batch note records the available counterparty name and IBAN, transaction amount, transaction and end-to-end identifiers and remittance details for each transaction in order. The note participates in both fingerprinting and stored movement comparison. Identical observations without a bank identifier remain indistinguishable across files. Reconcile grouped payments, fees and refunds manually. Never mix overlapping file formats for the same period.

Connected feeds require a separate provider decision. Compare a regulated account information provider with direct EBICS onboarding. Review consent, revocation, available accounts, booking identifiers, backfill, outage recovery and bank coverage before connecting. See the [Bundesbank PSD2 glossary](https://www.bundesbank.de/en/tasks/payment-systems/psd2/psd2-glossary-775962). This workflow imports files only.

Preserve [SIX transaction identifiers](https://www.six-group.com/dam/download/banking-services/standardization/sps/ig-cash-management-sps-2026-en.pdf#page=77) from the servicer, market infrastructure and account owner before falling back to entry numbers. Read the servicer reference from the entry first, then from its single transaction. Keep structured reversal references for duplicate detection and leave them out of automatic pairing.

[SIX §3.10](https://www.six-group.com/dam/download/banking-services/standardization/sps/ig-cash-management-sps-2025-en.pdf#page=35) describes original parties on returns. Preserve [ultimate parties](https://www.iso20022.org/message/mdr/12666/download/111#page=209) and party identifiers for payments made on behalf of others. Keep [local account identifiers](https://www.iso20022.org/message/mdr/12666/download/111#page=953) and their schemes in notes. Preserve both names and IBANs in the manual reconciliation note on returns and reversals. The booking direction alone cannot identify the counterparty.

[Handelsbanken §3.2](https://www.handelsbanken.com/tron/xgpu/info/contents/v1/document/76-111395#page=5) scopes entry numbers to one statement. Scope transaction numbers by debtor bank BIC when supplied as a proxy for the [first instructing agent](https://www.iso20022.org/message/mdr/12666/download/111#page=194). Missing bank identifiers can leave repeated transaction numbers ambiguous. Prefer the [SWIFT UETR](https://www.swift.com/payments/what-unique-end-end-transaction-reference-uetr) over sender transaction numbers and both over entry numbers. Pair a fallback entry number with the statement ID or, for incomplete files, the booking date. Identical entry numbers on the same day without statement or transaction IDs remain ambiguous.

Separate [charge bookings](https://www.swift.com/sites/default/files/files/pmpg-interbank-statement-creation-market-practice-final-version.pdf#page=28) use their charge ID, scoped entry number or row details because a UETR can refer to the underlying transfer. The [SWIFT return example, page 39](https://www.swift.com/sites/default/files/files/pmpg-interbank-statement-creation-market-practice-final-version.pdf#page=39) carries the original UETR. Separate RRTN, RPCR and XRTN returns and reversals from original transfers when falling back to transaction references.

Keep the complete [referred document information](https://www.iso20022.org/message/mdr/12666/download/111#page=219) when document numbers repeat across years. Only untyped or SCOR creditor references are candidates for pairing. Keep purchase orders and proprietary types in the note per [ISO §2.259](https://www.iso20022.org/message/mdr/12666/download/111#page=226).

Leave explicit purpose codes for manual review, including [REFU refunds](https://www.targobank.de/de/download/SME_Uebersicht_Purpose_Codes.pdf#page=4).

## Tests

[Format boundaries](../../../../../support/statements/electronic_test.go) · [Reconciliation](../../../../../support/statements/reconciliation_test.go) · [International statement scenarios](../../../../../tests/feature/bank_international_test.go)
