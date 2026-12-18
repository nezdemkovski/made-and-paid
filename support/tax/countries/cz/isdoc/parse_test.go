package isdoc

import (
	"testing"
)

const sample = `<?xml version="1.0" encoding="UTF-8"?>
<Invoice xmlns="http://isdoc.cz/namespace/2013" version="6.0.2">
  <DocumentType>1</DocumentType>
  <ID>FV-2026-117</ID>
  <UUID>4F2C2B8E-0000-0000-0000-000000000001</UUID>
  <IssueDate>2026-11-28</IssueDate>
  <TaxPointDate>2026-11-27</TaxPointDate>
  <VATApplicable>true</VATApplicable>
  <LocalCurrencyCode>CZK</LocalCurrencyCode>
  <CurrRate>1</CurrRate>
  <RefCurrRate>1</RefCurrRate>
  <AccountingSupplierParty><Party>
    <PartyIdentification><ID>27082440</ID></PartyIdentification>
    <PartyName><Name>Alza &amp; spol. a.s.</Name></PartyName>
    <PostalAddress><StreetName>Jankovcova</StreetName><BuildingNumber>1522/53</BuildingNumber>
      <CityName>Praha</CityName><PostalZone>17000</PostalZone>
      <Country><IdentificationCode>CZ</IdentificationCode><Name>Česká republika</Name></Country>
    </PostalAddress>
    <PartyTaxScheme><CompanyID>CZ27082440</CompanyID><TaxScheme>VAT</TaxScheme></PartyTaxScheme>
  </Party></AccountingSupplierParty>
  <InvoiceLines>
    <InvoiceLine><ID>1</ID><InvoicedQuantity unitCode="ks">2</InvoicedQuantity>
      <UnitPrice>500</UnitPrice><UnitPriceTaxInclusive>605</UnitPriceTaxInclusive>
      <ClassifiedTaxCategory><Percent>21</Percent><VATCalculationMethod>0</VATCalculationMethod></ClassifiedTaxCategory>
      <Item><Description>Klávesnice</Description></Item>
    </InvoiceLine>
  </InvoiceLines>
  <LegalMonetaryTotal><PayableAmount>1210</PayableAmount></LegalMonetaryTotal>
  <PaymentMeans><Payment><PaidAmount>1210</PaidAmount><PaymentMeansCode>42</PaymentMeansCode>
    <Details><PaymentDueDate>2026-12-12</PaymentDueDate><ID>123456789</ID><BankCode>0800</BankCode>
      <VariableSymbol>2026117</VariableSymbol></Details></Payment></PaymentMeans>
</Invoice>`

func str(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return *p
}

func TestParseReadsTheHeaderSupplierPaymentAndLines(t *testing.T) {
	t.Parallel()
	doc, ok := Parse([]byte(sample))
	if !ok {
		t.Fatal("not read as ISDOC")
	}

	for _, tc := range []struct{ field, got, want string }{
		{"number", str(doc.Number), "FV-2026-117"},
		{"issued on", doc.IssuedOn.String(), "2026-11-28"},
		{"taxable", doc.TaxableFulfillmentDue.String(), "2026-11-27"},
		{"due on", doc.DueOn.String(), "2026-12-12"},
		{"variable symbol", str(doc.PaymentReference), "2026117"},
		{"bank account", str(doc.BankAccountNumber), "123456789/0800"},
		{"currency", doc.Currency, "CZK"},
		{"total", doc.Total.String(), "1210"},
		{"supplier name", doc.Supplier.Name, "Alza & spol. a.s."},
		{"registration no", str(doc.Supplier.RegistrationNo), "27082440"},
		{"vat no", str(doc.Supplier.VatNo), "CZ27082440"},
		{"street", str(doc.Supplier.Street), "Jankovcova 1522/53"},
		{"city", str(doc.Supplier.City), "Praha"},
		{"zip", str(doc.Supplier.Zip), "17000"},
		{"country", str(doc.Supplier.Country), "CZ"},
		{"line name", doc.Lines[0].Name, "Klávesnice"},
		{"line quantity", doc.Lines[0].Quantity.String(), "2"},
		{"line unit", doc.Lines[0].UnitName, "ks"},
		{"line unit price", doc.Lines[0].UnitPrice.String(), "500"},
		{"line vat rate", doc.Lines[0].VatRate.String(), "21"},
	} {
		if tc.got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.field, tc.got, tc.want)
		}
	}
	if !doc.VatApplicable || len(doc.Lines) != 1 || doc.IBAN != nil {
		t.Errorf("got %+v", doc)
	}
}

func TestParseIgnoresOtherXML(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{"<root><ID>1</ID></root>", "<Invoice><ID>1</ID></Invoice>", `<isdoc>not xml`} {
		if doc, ok := Parse([]byte(raw)); ok || doc != nil {
			t.Errorf("%q read as %+v", raw, doc)
		}
	}
}

func TestParseDropsAnIBANOrBICThatFailsItsCheck(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ iban, bic, wantIBAN, wantBIC string }{
		{iban: "de89 3704 0044 0532 0130 00", bic: "cobadeffxxx", wantIBAN: "DE89370400440532013000", wantBIC: "COBADEFFXXX"},
		{iban: "DE89370400440532013001", bic: "COBA", wantIBAN: "<nil>", wantBIC: "<nil>"},
	} {
		doc, ok := Parse([]byte(`<Invoice xmlns="http://isdoc.cz/namespace/2013" version="6.0.2"><ID>1</ID>
  <PaymentMeans><Payment><Details><IBAN>` + tc.iban + `</IBAN><BIC>` + tc.bic + `</BIC></Details></Payment></PaymentMeans></Invoice>`))
		if !ok || str(doc.IBAN) != tc.wantIBAN || str(doc.SwiftBIC) != tc.wantBIC {
			t.Errorf("%s %s read as %q %q", tc.iban, tc.bic, str(doc.IBAN), str(doc.SwiftBIC))
		}
	}
}

func TestParseReadsAForeignCurrencyPrefixedElementsAndPieces(t *testing.T) {
	t.Parallel()
	doc, ok := Parse([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<i:Invoice xmlns:i="http://isdoc.cz/namespace/2013" version="6.0.2">
  <i:ID><![CDATA[INV/42]]></i:ID>
  <i:IssueDate>2026-11-28T10:00:00</i:IssueDate>
  <i:VATApplicable>false</i:VATApplicable>
  <i:LocalCurrencyCode>CZK</i:LocalCurrencyCode>
  <i:ForeignCurrencyCode>EUR</i:ForeignCurrencyCode>
  <i:CurrRate>25.03</i:CurrRate>
  <i:InvoiceLines><i:InvoiceLine>
    <i:InvoicedQuantity unitCode="C62">3</i:InvoicedQuantity>
    <i:UnitPrice>834.25</i:UnitPrice><i:UnitPriceCurr>33.33</i:UnitPriceCurr>
    <i:Note>Licence</i:Note>
  </i:InvoiceLine></i:InvoiceLines>
  <i:TaxTotal><i:TaxAmount>125.15</i:TaxAmount><i:TaxAmountCurr>5.00</i:TaxAmountCurr></i:TaxTotal>
  <i:LegalMonetaryTotal><i:PayableAmount>2502.75</i:PayableAmount><i:PayableAmountCurr>99.99</i:PayableAmountCurr></i:LegalMonetaryTotal>
  <i:PaymentMeans><i:Payment><i:Details><i:IBAN>DE89370400440532013000</i:IBAN><i:BIC>COBADEFFXXX</i:BIC></i:Details></i:Payment></i:PaymentMeans>
</i:Invoice>`))
	if !ok {
		t.Fatal("not read as ISDOC")
	}
	l := doc.Lines[0]
	if str(doc.Number) != "INV/42" || doc.IssuedOn.String() != "2026-11-28" || doc.Currency != "EUR" || doc.ExchangeRate.String() != "25.03" ||
		doc.VatTotal == nil || doc.VatTotal.String() != "5.00" || doc.Total.String() != "99.99" || doc.VatApplicable || doc.Supplier != nil || doc.TaxableFulfillmentDue != nil ||
		str(doc.IBAN) != "DE89370400440532013000" || str(doc.SwiftBIC) != "COBADEFFXXX" || doc.BankAccountNumber != nil {
		t.Errorf("got %+v", doc)
	}
	if l.Name != "Licence" || l.UnitName != "" || l.Quantity.String() != "3" || l.UnitPrice.String() != "33.33" || l.VatRate.String() != "0" {
		t.Errorf("line %+v", l)
	}
}
