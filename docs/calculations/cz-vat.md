# Czech VAT returns, statements and registration turnover

> **Historical snapshot.** The narrative predates the [scenario corrections](reviews.md#scenario-corrections). Status columns reflect the latest review. Use the [current register](README.md#all-rules) for the latest status of each rule.

[Map](README.md) · [Tax calculations and tests](tax.md) · [Reports and tests](reports.md)

Code snapshot `c569ad6`, 23 December 2026. Unless specified, the review covers **2026**, ordinary filings and amounts in CZK. Sections refer to [Act 235/2004 Sb., consolidated text for 2026][law]. The Ministry of Finance publishes the form specifications. For control statements, the review follows the instructions applicable before 1 January 2027, even where the portal already describes later amendments.

Each conclusion covers only the stated case. Selected examples were exercised with the Go serializer and local XSDs. See the [audit](audit.md) for the limits of these checks. RC means reverse charge.

## Registration turnover, 1 January 2025 through 31 December 2026

| ID | Calculation | Current status |
|---|---|---|
| [REP-20](countries/cz/vat/REP-20-annual-vat-turnover-source.md) | Annual VAT turnover source | Verified |
| [REP-21](countries/cz/vat/REP-21-turnover-after-reverse-charge.md) | Turnover after reverse charge | Verified |
| [REP-22](countries/cz/vat/REP-22-turnover-limit-progress.md) | Turnover limit progress | Verified |

## Documents, periods and entitlement to deduct

| ID | Calculation | Current status |
|---|---|---|
| [TAX-23](countries/cz/vat/TAX-23-vat-filing-document-selection.md) | VAT filing document selection | Verified |
| [TAX-24](countries/cz/vat/TAX-24-monthly-and-quarterly-vat-periods.md) | Monthly and quarterly VAT periods | Verified |
| [TAX-25](countries/cz/vat/TAX-25-vat-partner-region.md) | VAT partner region | Verified |
| [TAX-26](countries/cz/vat/TAX-26-vat-rate-bands.md) | VAT rate bands | Verified |
| [TAX-27](countries/cz/vat/TAX-27-vat-filing-exclusions.md) | VAT filing exclusions | Product |
| [TAX-28](countries/cz/vat/TAX-28-partial-vat-deduction.md) | Partial VAT deduction | Verified |

## VAT return DPHDP3

| ID | Calculation | Current status |
|---|---|---|
| [TAX-29](countries/cz/vat/TAX-29-ordinary-vat-sales.md) | Ordinary VAT sales | Verified |
| [TAX-30](countries/cz/vat/TAX-30-reverse-charge-sales.md) | Reverse-charge sales | Verified |
| [TAX-31](countries/cz/vat/TAX-31-reverse-charge-purchases.md) | Reverse-charge purchases | Verified |
| [TAX-32](countries/cz/vat/TAX-32-input-vat-return-lines.md) | Input VAT return lines | Verified |
| [TAX-33](countries/cz/vat/TAX-33-vat-return-line-rounding.md) | VAT return line rounding | Partial |
| [TAX-34](countries/cz/vat/TAX-34-vat-payable-or-refundable.md) | VAT payable or refundable | Verified |

## Control statement DPHKH1 and recapitulative statement DPHSHV

| ID | Calculation | Current status |
|---|---|---|
| [TAX-35](countries/cz/vat/TAX-35-control-statement-detail-threshold.md) | Control statement detail threshold | Verified |
| [TAX-36](countries/cz/vat/TAX-36-reverse-charge-control-statement.md) | Reverse-charge control statement | Verified |
| [TAX-37](countries/cz/vat/TAX-37-eu-recapitulative-statement.md) | EU recapitulative statement | Partial |
| [TAX-38](countries/cz/vat/TAX-38-vat-overview-by-rate.md) | VAT overview by rate | Product |
| [TAX-56](countries/cz/vat/TAX-56-epo-monetary-field-formatting.md) | EPO monetary field formatting | Verified |

[law]: https://www.zakonyprolidi.cz/cs/2004-235
[registration]: https://financnisprava.gov.cz/assets/cs/prilohy/d-seznam-dani/11977_25_Informace_ke_zmenam_v_platcovstv2025.pdf#page=3
[rates]: https://financnisprava.gov.cz/assets/cs/prilohy/d-seznam-dani/Informace_GFR_ke_zmenam_sazeb_DPH_od_1_1_2024.pdf
[dp]: https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHDP3
[kh]: https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHKH1
[sh]: https://adisspr.mfcr.cz/dpr/adis/idpr_pub/epo2_info/popis_struktury_detail.faces?zkratka=DPHSHV
[faq]: https://financnisprava.gov.cz/cs/dane/dane/dan-z-pridane-hodnoty/kontrolni-hlaseni-dph/caste-dotazy-a-odpovedi
