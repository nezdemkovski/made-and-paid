package xinvoice_test

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/invopop/gobl/num"

	"app/support/tax"
	"app/support/tax/countries/de/xinvoice"
	"app/support/tax/country"
	"app/support/tax/documents"
)

const invoice = `{"$schema": "https://gobl.org/draft-0/bill/invoice", "$regime": "DE", "currency": "EUR",
	"issue_date": "2026-12-01", "code": "2026-0001",
	"supplier": {"name": "Muster GmbH", "tax_id": {"country": "DE", "code": "111111125"},
		"people": [{"name": {"given": "Anna", "surname": "Muster"}}], "emails": [{"addr": "anna@example.com"}],
		"telephones": [{"num": "+49301234567"}], "inboxes": [{"email": "rechnung@example.com"}],
		"addresses": [{"street": "Hauptstraße", "num": "1", "locality": "Berlin", "code": "10115", "country": "DE"}]},
	"customer": {"name": "Kunde AG", "tax_id": {"country": "DE", "code": "282741168"},
		"inboxes": [{"email": "ap@kunde.example"}],
		"addresses": [{"street": "Ring", "num": "2", "locality": "München", "code": "80331", "country": "DE"}]},
	"ordering": {"code": "PO-77"},
	"payment": {"instructions": {"key": "credit-transfer+sepa", "credit_transfer": [{"iban": "DE89370400440532013000"}]},
		"terms": {"due_dates": [{"date": "2026-12-15", "percent": "100%"}]}},
	"lines": [{"quantity": "10", "item": {"name": "Beratung", "price": "180"}, "taxes": [{"cat": "VAT", "rate": "standard"}]}]}`

func write(t *testing.T, key country.FormatKey, body string) (string, error) {
	t.Helper()
	reg := tax.NewRegistry()
	format, ok := reg.Format(key)
	if !ok {
		t.Fatalf("no format %s", key)
	}
	inv, err := documents.Prepare(json.RawMessage(body), documents.Options{UnitKey: reg.UnitKey})
	if err != nil {
		t.Fatal(err)
	}
	f, err := format.Write(inv, country.FormatOptions{})
	return string(f.Data), err
}

func contains(t *testing.T, doc string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(doc, w) {
			t.Errorf("missing %s in %.4000s", w, doc)
		}
	}
}

func TestAnXRechnungIsUBLWithTheBuyerReferenceTotalsAndIBAN(t *testing.T) {
	t.Parallel()
	doc, err := write(t, xinvoice.FormatXRechnung, invoice)
	if err != nil {
		t.Fatal(err)
	}
	contains(t, doc,
		"<cbc:CustomizationID>urn:cen.eu:en16931:2017#compliant#urn:xeinkauf.de:kosit:xrechnung_3.0</cbc:CustomizationID>",
		"<cbc:InvoiceTypeCode>380</cbc:InvoiceTypeCode>", "<cbc:BuyerReference>PO-77</cbc:BuyerReference>",
		`<cbc:TaxAmount currencyID="EUR">342.00</cbc:TaxAmount>`, `<cbc:PayableAmount currencyID="EUR">2142.00</cbc:PayableAmount>`,
		"<cbc:ID>DE89370400440532013000</cbc:ID>",
	)
}

func TestAnXRechnungDeliversToTheBuyerWithoutRepeatingItsContact(t *testing.T) {
	t.Parallel()
	body := strings.Replace(invoice, `"inboxes": [{"email": "ap@kunde.example"}]`, `"inboxes": [{"email": "ap@kunde.example"}], "emails": [{"addr": "buchhaltung@kunde.example"}]`, 1)
	doc, err := write(t, xinvoice.FormatXRechnung, body)
	if err != nil {
		t.Fatal(err)
	}
	start, end := strings.Index(doc, "<cac:DeliveryParty>"), strings.Index(doc, "</cac:DeliveryParty>")
	if start < 0 || end < start {
		t.Fatalf("no delivery party in %.4000s", doc)
	}
	if party := doc[start:end]; !strings.Contains(party, "Kunde AG") || strings.Contains(party, "<cac:Contact>") {
		t.Errorf("the delivery party should name the buyer without its contact (UBL-CR-398): %s", party)
	}
}

func TestZUGFeRDStatesTheDeliveryDate(t *testing.T) {
	t.Parallel()
	for body, delivered := range map[string]string{
		invoice: "20261201",
		strings.Replace(invoice, `"issue_date"`, `"op_date": "2026-11-30", "issue_date"`, 1): "20261130",
	} {
		doc, err := write(t, xinvoice.FormatZUGFeRD, body)
		if err != nil {
			t.Fatal(err)
		}
		contains(t, doc, "<ram:ID>urn:cen.eu:en16931:2017</ram:ID>", "<ram:DuePayableAmount>2142.00</ram:DuePayableAmount>")
		event := `<ram:ActualDeliverySupplyChainEvent><ram:OccurrenceDateTime><udt:DateTimeStringformat="102">` + delivered
		if !strings.Contains(strings.Join(strings.Fields(doc), ""), event) {
			t.Errorf("no delivery on %s", delivered)
		}
	}
}

func TestXRechnungRequiresABuyerReferenceWhereZUGFeRDDoesNot(t *testing.T) {
	t.Parallel()
	without := strings.Replace(invoice, `"ordering": {"code": "PO-77"},`, "", 1)
	_, err := write(t, xinvoice.FormatXRechnung, without)
	var refused *documents.RefusedError
	if !errors.As(err, &refused) || !strings.Contains(err.Error(), "ordering is required (BR-DE-15)") {
		t.Fatalf("want a BR-DE-15 refusal, got %v", err)
	}
	if _, err := write(t, xinvoice.FormatZUGFeRD, without); err != nil {
		t.Fatalf("ZUGFeRD without a buyer reference: %v", err)
	}
}

func TestAnInvoiceWithoutVATFromAGermanSupplierIsASmallBusinessExemption(t *testing.T) {
	t.Parallel()
	untaxed := strings.Replace(invoice, `, "taxes": [{"cat": "VAT", "rate": "standard"}]`, "", 1)
	if doc, err := write(t, xinvoice.FormatXRechnung, untaxed); err != nil || strings.Contains(doc, "§ 19") {
		t.Errorf("an invoice without the small-business mark states the exemption: %v", err)
	}
	body := strings.Replace(untaxed, `"issue_date"`, `"meta": {"small-business": "Steuerfrei als Kleinunternehmer gemäß § 19 UStG."}, "issue_date"`, 1)
	doc, err := write(t, xinvoice.FormatXRechnung, body)
	if err != nil {
		t.Fatal(err)
	}
	contains(t, doc,
		"<cbc:ID>E</cbc:ID>", "<cbc:TaxExemptionReason>Steuerfrei als Kleinunternehmer gemäß § 19 UStG.</cbc:TaxExemptionReason>",
		`<cbc:TaxAmount currencyID="EUR">0.00</cbc:TaxAmount>`, `<cbc:PayableAmount currencyID="EUR">1800.00</cbc:PayableAmount>`,
	)
}

func TestReadAnXRechnungAsAReceivedInvoice(t *testing.T) {
	t.Parallel()
	for _, key := range []country.FormatKey{xinvoice.FormatXRechnung, xinvoice.FormatZUGFeRD} {
		doc, err := write(t, key, invoice)
		if err != nil {
			t.Fatal(err)
		}
		got, ok := xinvoice.Read([]byte(doc))
		if !ok {
			t.Fatalf("%s: not read", key)
		}
		if *got.Number != "2026-0001" || got.IssuedOn.String() != "2026-12-01" || got.DueOn.String() != "2026-12-15" ||
			got.Currency != "EUR" || !got.VatApplicable || got.Total.String() != "2142.00" || got.VatTotal.String() != "342.00" ||
			*got.IBAN != "DE89370400440532013000" || *got.Supplier.VatNo != "DE111111125" || *got.Supplier.City != "Berlin" {
			t.Errorf("%s: read %+v", key, got)
		}
		if len(got.Lines) != 1 || got.Lines[0].Quantity.String() != "10" || got.Lines[0].UnitPrice.String() != "180.00" || got.Lines[0].UnitName != "" ||
			got.Lines[0].VatRate.Compare(decimalAmount(t, "19")) != 0 {
			t.Errorf("%s: lines %+v", key, got.Lines)
		}
	}
	if _, ok := xinvoice.Read([]byte(`<Invoice xmlns="http://isdoc.cz/namespace/2013"/>`)); ok {
		t.Error("an ISDOC document read as a German invoice")
	}
}

func decimalAmount(t *testing.T, s string) num.Amount {
	t.Helper()
	a, err := num.AmountFromString(s)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestReadTheInvoiceInsideAZUGFeRDPDF(t *testing.T) {
	t.Parallel()
	pdf, err := os.ReadFile("testdata/zugferd.pdf")
	if err != nil {
		t.Fatal(err)
	}
	got, ok := xinvoice.Read(pdf)
	if !ok {
		t.Fatal("the PDF was not read")
	}
	if *got.Number != "2026-0001" || got.Currency != "EUR" || got.Total.String() != "1800.00" || got.VatApplicable ||
		*got.IBAN != "DE89370400440532013000" || got.Supplier.VatNo != nil || *got.Supplier.City != "Berlin" ||
		len(got.Lines) != 1 || got.Lines[0].Name != "Beratung" || !got.Lines[0].VatRate.IsZero() {
		t.Errorf("read %+v", got)
	}
	if _, ok := xinvoice.Read([]byte("%PDF-1.7 no attachments")); ok {
		t.Error("a PDF without an invoice was read")
	}
}

func TestForeignInvoicePreservesHoursAndLeavesExchangeRateUnset(t *testing.T) {
	doc, err := write(t, xinvoice.FormatXRechnung, invoice)
	if err != nil {
		t.Fatal(err)
	}
	doc = strings.ReplaceAll(strings.ReplaceAll(doc, "EUR", "USD"), `unitCode="C62"`, `unitCode="HUR"`)
	got, ok := xinvoice.Read([]byte(doc))
	if !ok || got.Currency != "USD" || !got.ExchangeRate.IsZero() ||
		got.Total == nil || got.Total.String() != "2142.00" || got.VatTotal == nil || got.VatTotal.String() != "342.00" {
		t.Fatalf("foreign invoice: %+v", got)
	}
	if len(got.Lines) != 1 || got.Lines[0].UnitName != "h" || got.Lines[0].Quantity.String() != "10" || got.Lines[0].UnitPrice.String() != "180.00" {
		t.Errorf("foreign invoice lines: %+v", got.Lines)
	}
}

func TestInvalidTaxRateRefusesTheEnvelope(t *testing.T) {
	inv, err := documents.Prepare(json.RawMessage(invoice), documents.Options{UnitKey: tax.NewRegistry().UnitKey})
	if err != nil {
		t.Fatal(err)
	}
	inv.Lines[0].Taxes[0].Rate = "invalid"
	file, err := xinvoice.XRechnung.Write(inv, country.FormatOptions{})
	var refused *documents.RefusedError
	if len(file.Data) != 0 || !errors.As(err, &refused) || err.Error() != "documents: refused: xinvoice: envelope: calculation: invalid: 'invalid' rate not defined for key 'standard' in category 'VAT'" {
		t.Fatalf("got %v", err)
	}
}
