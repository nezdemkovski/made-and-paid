package documents

import (
	"strings"
	"testing"

	"github.com/invopop/gobl/tax"
	"go.laravel.com/date"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
	"app/support/tax/countries/de/xinvoice"
)

func TestGermanSupplierDispatchToThirdTerritoryIsIndependentOfBillingCountry(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	for _, buyer := range []string{"DE", "AT", "US"} {
		t.Run(buyer, func(t *testing.T) {
			c := germanInvoice(models.PartySnapshot{VatNo: new("DE111111125"), VatMode: models.VatModeVatPayer, VatPayer: true, FullName: new("Anna Muster"), Phone: new("+49 30 1234567"), Email: new("anna@muster.example")}, true)
			c.Client.Country, c.Client.Email, c.Details.OrderNumber = &buyer, new("buyer@example.org"), new("PO-123")
			switch buyer {
			case "US":
				c.Client.City, c.Client.Zip = new("Boston"), new("02108")
			case "AT":
				c.Client.City, c.Client.Zip = new("Wien"), new("1010")
				c.Client.VatNo = new("ATU12345675")
			}
			supplied, _ := date.Parse("2026-11-30")
			c.Details.TaxPointDate = &supplied
			c.Lines = germanSale().Lines
			inv, err := toGobl(ctx, c)
			if err != nil {
				t.Fatal(err)
			}
			if key := inv.Lines[0].Taxes.Get(tax.CategoryVAT).Key; key == tax.KeyExport {
				t.Fatal("undeclared line received an export exemption")
			}
			c.Lines[0].VatTreatment = models.VatExport
			inv, err = toGobl(ctx, c)
			if err != nil {
				t.Fatal(err)
			}
			if key := inv.Lines[0].Taxes.Get(tax.CategoryVAT).Key; key != tax.KeyExport {
				t.Errorf("declared export received %q", key)
			}
			totals, err := Calculate(ctx, c)
			if err != nil || totals.VatTotal.String() != "0.00" || totals.Total.String() != "100.00" {
				t.Errorf("VAT %s, total %s, err %v", totals.VatTotal, totals.Total, err)
			}
			xml, err := Export(ctx, c, xinvoice.FormatXRechnung)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Count(string(xml.Data), "<cbc:PostalZone>"+*c.Client.Zip+"</cbc:PostalZone>") != 1 || strings.Contains(string(xml.Data), "<cac:DeliveryLocation>") {
				t.Error("XRechnung must preserve the buyer address without asserting delivery there")
			}
			for _, want := range []string{"<cbc:StartDate>2026-11-30</cbc:StartDate>", "<cbc:EndDate>2026-11-30</cbc:EndDate>", "<cbc:ID>G</cbc:ID>", "<cbc:TaxExemptionReasonCode>VATEX-EU-G</cbc:TaxExemptionReasonCode>", `<cbc:PayableAmount currencyID="EUR">100.00</cbc:PayableAmount>`} {
				if !strings.Contains(string(xml.Data), want) {
					t.Errorf("missing %s", want)
				}
			}
			cii, err := Export(ctx, c, xinvoice.FormatZUGFeRD)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(strings.Join(strings.Fields(string(cii.Data)), ""), `<ram:ActualDeliverySupplyChainEvent><ram:OccurrenceDateTime><udt:DateTimeStringformat="102">20261130`) {
				t.Error("missing November delivery date")
			}
			for _, raw := range [][]byte{xml.Data, cii.Data} {
				imported, ok := xinvoice.Read(raw)
				if !ok || imported.TaxableFulfillmentDue == nil || imported.TaxableFulfillmentDue.String() != supplied.String() {
					t.Errorf("missing received supply date: %+v", imported)
				}
			}
			if strings.Contains(string(cii.Data), "<ram:ShipToTradeParty>") || strings.Count(string(cii.Data), "<ram:PostcodeCode>"+*c.Client.Zip+"</ram:PostcodeCode>") != 1 {
				t.Error("ZUGFeRD must preserve the buyer address without duplicating it as a shipping address")
			}
			for _, want := range []string{"<ram:CategoryCode>G</ram:CategoryCode>", "<ram:ExemptionReasonCode>VATEX-EU-G</ram:ExemptionReasonCode>", "<ram:DuePayableAmount>100.00</ram:DuePayableAmount>"} {
				if !strings.Contains(string(cii.Data), want) {
					t.Errorf("missing %s", want)
				}
			}
		})
	}
}
