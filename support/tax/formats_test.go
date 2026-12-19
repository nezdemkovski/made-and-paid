package tax_test

import (
	"encoding/json"
	"encoding/xml"
	"strings"
	"testing"

	"app/support/tax"
	"app/support/tax/country"
	"app/support/tax/documents"
)

const (
	supplier = `{"name": "Jan Novák", "tax_id": {"country": "CZ", "code": "12345679"}}`
	customer = `{"name": "Acme s.r.o.", "tax_id": {"country": "CZ", "code": "09982434"}}`
	address  = `"addresses": [{"street": "Dlouhá 1", "locality": "Praha", "code": "11000", "country": "CZ"}]`
)

func invoice(extra, lines string) json.RawMessage {
	return json.RawMessage(`{"$schema": "https://gobl.org/draft-0/bill/invoice", "$regime": "CZ",
		"issue_date": "2026-12-01", "code": "2026-0001",
		"supplier": ` + supplier + `, "customer": ` + customer + `,
		"lines": [` + lines + `]` + extra + `}`)
}

func line(qty, price, percent string) string {
	return `{"quantity": "` + qty + `", "item": {"name": "Služba", "price": "` + price + `"},
		"taxes": [{"cat": "VAT", "percent": "` + percent + `"}]}`
}

func write(t *testing.T, key country.FormatKey, doc json.RawMessage, units []string) (string, error) {
	t.Helper()
	reg := tax.NewRegistry()
	writer, ok := reg.Format(key)
	if !ok {
		t.Fatalf("no format %s", key)
	}
	inv, err := documents.Prepare(doc, documents.Options{UnitNames: units, UnitKey: reg.UnitKey})
	if err != nil {
		return "", err
	}
	f, err := writer.Write(inv, country.FormatOptions{UnitNames: units})
	return string(f.Data), err
}

func TestISDOC(t *testing.T) {
	t.Parallel()
	doc, err := write(t, "isdoc", invoice(
		`, "op_date": "2026-11-30", "payment": {"advances": [{"description": "Z", "amount": "200", "meta": {"kind": "deposit"}}]}`,
		line("2", "500", "21%")), []string{"Kus"})
	if err != nil {
		t.Fatal(err)
	}
	var parsed struct{ XMLName xml.Name }
	if err := xml.Unmarshal([]byte(doc), &parsed); err != nil || parsed.XMLName.Local != "Invoice" {
		t.Fatalf("not ISDOC XML: %v", err)
	}
	for _, want := range []string{
		"<DocumentType>1</DocumentType>", "<TaxPointDate>2026-11-30</TaxPointDate>", "<TaxAmount>210.00</TaxAmount>",
		"<PaidDepositsAmount>200.00</PaidDepositsAmount>", "<PayableAmount>1010.00</PayableAmount>",
		`<InvoicedQuantity unitCode="Kus">2</InvoicedQuantity>`,
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestISDOCNamesAUnitWithoutANameTheCzechWay(t *testing.T) {
	t.Parallel()
	withUnit := `{"quantity": "1", "item": {"name": "Služba", "price": "100", "unit": "h"}, "taxes": [{"cat": "VAT", "percent": "21%"}]}`
	doc, err := write(t, "isdoc", invoice("", withUnit), nil)
	if err != nil || !strings.Contains(doc, `<InvoicedQuantity unitCode="hod">1</InvoicedQuantity>`) {
		t.Fatalf("%v: %.2000s", err, doc)
	}
}

func TestPeppolUBL(t *testing.T) {
	t.Parallel()
	body := string(invoice(`, "payment": {"terms": {"due_dates": [{"date": "2026-12-15", "percent": "100%"}]}}`, line("2", "500", "21%")))
	body = strings.Replace(body, `"name": "Jan Novák",`, `"name": "Jan Novák", `+address+`,`, 1)
	body = strings.Replace(body, `"name": "Acme s.r.o.",`, `"name": "Acme s.r.o.", `+address+`,`, 1)
	doc, err := write(t, "peppol-ubl", json.RawMessage(body), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"urn:oasis:names:specification:ubl:schema:xsd:Invoice-2",
		"<cbc:CustomizationID>urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:billing:3.0</cbc:CustomizationID>",
		"<cbc:ID>2026-0001</cbc:ID>", "<cbc:IssueDate>2026-12-01</cbc:IssueDate>",
		`<cbc:PayableAmount currencyID="CZK">1210.00</cbc:PayableAmount>`,
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("missing %s in %.3000s", want, doc)
		}
	}
}

func TestFormatRefusals(t *testing.T) {
	t.Parallel()
	if _, ok := tax.NewRegistry().Format("xxx"); ok {
		t.Error("an unknown format exists")
	}
	if _, err := write(t, "peppol-ubl", invoice("", line("1", "100", "21%")), nil); err == nil {
		t.Error("a Peppol invoice without the parties' addresses")
	}
	if _, err := write(t, "isdoc", invoice("", line("1", "100", "21%")), []string{"ks", "h"}); err == nil {
		t.Error("unit names that do not match the lines")
	}
	if _, err := write(t, "isdoc", json.RawMessage(`"x"`), nil); err == nil {
		t.Error("an invoice that is not a document")
	}
}
