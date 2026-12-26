package xinvoice_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/invopop/gobl/tax"

	"app/support/tax/countries/de/xinvoice"
	"app/support/tax/country"
	"app/support/tax/documents"
)

func TestImportedCreditRestoresTheSignedAmountsAndQuantity(t *testing.T) {
	body := strings.NewReplacer(`"code": "2026-0001"`, `"code":"C-1","type":"credit-note","preceding":[{"code":"2026-0001","issue_date":"2026-11-01"}]`, `"quantity": "10"`, `"quantity":"-10"`).Replace(invoice)
	xml, err := write(t, xinvoice.FormatXRechnung, body)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := xinvoice.Read([]byte(xml))
	if !ok || got.Total == nil || got.VatTotal == nil || got.Total.String() != "-2142.00" || got.VatTotal.String() != "-342.00" || len(got.Lines) != 1 || got.Lines[0].Quantity.String() != "-10" {
		t.Fatalf("imported credit: %+v", got)
	}
	inv, err := documents.Prepare([]byte(body), documents.Options{})
	if err != nil {
		t.Fatal(err)
	}
	inv.SetTags(tax.TagBypass)
	file, err := xinvoice.XRechnung.Write(inv, country.FormatOptions{})
	var refusal *documents.RefusedError
	if !errors.As(err, &refusal) || refusal.Err.Error() != "cannot invert an invoice with tag bypass" || len(file.Data) != 0 {
		t.Fatalf("bypassed credit: %v, %d bytes", err, len(file.Data))
	}
}

func TestImportUsesOnlyASingleDayInvoicePeriodForMissingDelivery(t *testing.T) {
	xml, err := write(t, xinvoice.FormatXRechnung, invoice)
	if err != nil {
		t.Fatal(err)
	}
	before, rest, found := strings.Cut(xml, "<cac:Delivery>")
	_, after, end := strings.Cut(rest, "</cac:Delivery>")
	if !found || !end {
		t.Fatal("missing delivery in source invoice")
	}
	before += `<cac:InvoicePeriod><cbc:StartDate>2026-11-20</cbc:StartDate><cbc:EndDate>2026-11-20</cbc:EndDate></cac:InvoicePeriod>`
	got, ok := xinvoice.Read([]byte(before + after))
	if !ok || got.TaxableFulfillmentDue == nil || got.TaxableFulfillmentDue.String() != "2026-11-20" {
		t.Fatalf("single-day period: %+v", got)
	}
	got, ok = xinvoice.Read([]byte(strings.Replace(before, "2026-11-20</cbc:EndDate>", "2026-11-21</cbc:EndDate>", 1) + after))
	if !ok || got.TaxableFulfillmentDue != nil {
		t.Fatalf("multi-day period: %+v", got)
	}
}
