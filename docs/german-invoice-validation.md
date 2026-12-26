# German invoice validation

The [independent validation job](../.github/workflows/german-invoices.yml) issues synthetic invoices through the application with PostgreSQL and Gotenberg. The [fixture test](../tests/feature/german_validation_test.go) downloads the same XRechnung UBL and ZUGFeRD PDF files as an authenticated seller. It runs only when the script sets an output directory.

## Run locally

Install the project Go toolchain, Java 21, Python 3.10 or later, Poppler utilities, curl, unzip and shasum. Use a disposable test database as described in [Contributing](../CONTRIBUTING.md#local-checks). Run from the repository root.

```sh
docker compose -f compose.dev.yaml up -d --wait postgres pdf
scripts/validate-german-invoices.sh
```

The [runner](../scripts/validate-german-invoices.sh) verifies SHA-256 digests before using downloaded dependencies. It runs the validators locally and removes its temporary files on exit. To review a tool upgrade, verify its release and digest, update the pin and rerun the positive and negative checks together.

## What passes

- [KoSIT Validator 1.6.3](https://github.com/itplr-kosit/validator/releases/tag/v1.6.3) with [XRechnung 3.0.2 rules dated 31 August 2026](https://github.com/itplr-kosit/validator-configuration-xrechnung/releases/tag/v2026-08-31) must match an XRechnung UBL scenario and accept the document after schema and Schematron checks.
- [Mustang CLI 2.27.0](https://repo.maven.apache.org/maven2/org/mustangproject/Mustang-CLI/2.27.0/) must validate the EN 16931 XML and the PDF separately. The embedded veraPDF report must confirm PDF/A-3 compliance. The overall status alone can mask a failed PDF check.
- The [comparison](../scripts/check-german-invoices.py) extracts the embedded factur-x.xml and the visible PDF text with Poppler. It compares the full invoice number in the PDF heading and both XML files with the issued number on the invoice page. It also checks the currency and displayed amount against the structured totals. It also checks the structured document type, net and VAT against independent expectations. Credit notes express positive credit magnitudes in XML and negative balances in print. The paid advance receipt displays EUR 119 received and encodes EUR 119 prepaid with zero outstanding. The final invoice deducts that payment once.
- Cases cover a small business, mixed 19% and 7% rates, a credit, a supplementary charge, a discount, a USD sale with EUR tax, an advance receipt and its final invoice, reverse charge, an intra-Community supply and an export. A combined intra-Community and export invoice must prompt the issuer to split the consignments for structured output. KoSIT rule BR-IC-12 requires a delivery country for intra-Community supplies and the billing address cannot establish the export destination.
- Negative controls reject a printed heading with an extra digit even when the expected number appears elsewhere. Negative fixtures must fail for a removed buyer reference (BR-DE-15), inconsistent CII payable amount (BR-CO-16) and an incorrect PDF/A part declaration.

## Interpreting diagnostics

KoSIT can accept a file with warnings. UBL-CR-397 concerns delivery party legal details. BR-DE-17 advises a narrower set of type codes than the supplementary debit note 383 and advance 386. Mustang may also report XRechnung-specific notices when checking the EN 16931 Factur-X profile. Review warnings against recipient requirements.

This is a regression check on synthetic cases. It does not certify buyer acceptance, validate every visible field or prove tax eligibility. See the [German calculation register](calculations/de.md) for the scope of each rule and the [production PDF gate](calculations/countries/de/einvoicing/DE-10-zugferd-pdf-release-gate.md) for runtime behavior.
