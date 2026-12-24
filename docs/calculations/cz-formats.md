# Czech currency, document exchange, banking and EET

> **Historical snapshot.** The narrative predates the [scenario corrections](reviews.md#scenario-corrections). Status columns reflect the latest review. Use the [current register](README.md#all-rules) for the latest status of each rule.

Reviewed on 23 December 2026 against `c569ad6`. Each status covers the specific calculation described. Verified means the source and implementation agree by inspection. Examples are arithmetic checks or links to existing test cases. This review did not run tests, submit sales or certify complete documents. [Calculation map](tax.md).

## Foreign currency and VAT

The VAT references use [Act 235/2004 Sb., 2026 wording](https://e-sbirka.gov.cz/sb/2004/235?odkazId=214802077). A published rate, the rate applicable to the taxpayer and a rate entered on a document can differ.

| ID | Calculation | Current status |
|---|---|---|
| [TAX-39](countries/cz/currency/TAX-39-cnb-rate-per-currency-unit.md) | ČNB rate per currency unit | Verified |
| [TAX-40](countries/cz/currency/TAX-40-invoice-conversion-into-local-currency.md) | Invoice conversion into local currency | Verified |
| [TAX-41](countries/cz/currency/TAX-41-advance-settlement-in-local-currency.md) | Advance settlement in local currency | Verified |

## ISDOC 6.0.2

The [specification](https://isdoc.cz/6.0.2/doc/isdoc.html) defines the exchange format. Import recovery and internal precision are local choices. The [exporter declares 6.0.2](../../support/tax/countries/cz/isdoc/isdoc.go#L190).

| ID | Calculation | Current status |
|---|---|---|
| [TAX-42](countries/cz/isdoc/TAX-42-isdoc-exchange-rate-units.md) | ISDOC exchange-rate units | Verified |
| [TAX-43](countries/cz/isdoc/TAX-43-isdoc-unit-price-reconstruction.md) | ISDOC unit price reconstruction | Product |
| [TAX-44](countries/cz/isdoc/TAX-44-isdoc-advance-allocation.md) | ISDOC advance allocation | Verified |
| [TAX-45](countries/cz/isdoc/TAX-45-isdoc-amount-payable.md) | ISDOC amount payable | Verified |
| [TAX-57](countries/cz/isdoc/TAX-57-isdoc-unit-price-precision.md) | ISDOC unit price precision | Product |
| [TAX-58](countries/cz/isdoc/TAX-58-isdoc-credit-note-signs.md) | ISDOC credit note signs | Verified |

## Czech account numbers and QR payments

| ID | Calculation | Current status |
|---|---|---|
| [TAX-46](countries/cz/banking/TAX-46-czech-iban-construction.md) | Czech IBAN construction | Verified |
| [TAX-47](countries/cz/banking/TAX-47-czech-account-validation.md) | Czech account validation | Verified |
| [TAX-48](countries/cz/banking/TAX-48-qr-payment-amount.md) | QR payment amount | Verified |

## EET 2.0

[Act 180/2026 Sb., wording from 1 January 2027](https://e-sbirka.gov.cz/sb/2026/180/2027-01-01) governs the following sales. The [public pilot from 18 December 2026](https://eet.gov.cz/cs/eet-2-0-je-ve-zkusebnim-provozu-dostupna-verejnost-1568) is separate. The authority says it will disregard pilot sales recorded in 2026. Technical checks use the [16 December 2026 interface release](https://eet.gov.cz/cs/pro-vyvojare/dokumenty-ke-stazeni).

| ID | Calculation | Current status |
|---|---|---|
| [TAX-49](countries/cz/eet/TAX-49-eet-sale-amount.md) | EET sale amount | Verified |
| [TAX-50](countries/cz/eet/TAX-50-eet-reversal-amount.md) | EET reversal amount | Verified |
| [TAX-51](countries/cz/eet/TAX-51-eet-receipt-amount-and-time.md) | EET receipt amount and time | Verified |
| [TAX-52](countries/cz/eet/TAX-52-eet-delivery-attempts.md) | EET delivery attempts | Verified |
| [TAX-53](countries/cz/eet/TAX-53-eet-renewal-window.md) | EET renewal window | Verified |
| [TAX-54](countries/cz/eet/TAX-54-eet-expiry-warning.md) | EET expiry warning | Product |
| [TAX-55](countries/cz/eet/TAX-55-abandoned-eet-sale-cleanup.md) | Abandoned EET sale cleanup | Product |

## Receipt review · 24 December 2026

For EET 2.0 from 1 January 2027, [Act 180/2026 §§ 6, 16–17](https://www.zakonyprolidi.cz/cs/2026-180#p16) and [GFŘ guidance p. 14](https://eet.gov.cz/assets/cs/cmsmedia/Metodicky_pokyn_EET_2-0_verze_1-0.pdf#page=14) distinguish the advance from the balance. [TAX-49](countries/cz/eet/TAX-49-eet-sale-amount.md) now checks an unreported remote advance, a selected contact advance and a later contact balance at separate instants. The HTTP tests use a fake EET service. [DOC-25](shared/payments/DOC-25-unapplied-proforma-payments.md) also preserves the paid advance through settlement under [VAT Act § 37a](https://www.zakonyprolidi.cz/cs/2004-235/zneni-20260101#p37a) for 2026.
