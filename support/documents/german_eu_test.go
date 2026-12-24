package documents

import (
	"strings"
	"testing"

	"github.com/invopop/gobl/tax"
	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
	"app/support/tax/countries/de/xinvoice"
	"app/support/tax/country"
)

func TestGermanIntraCommunityGoodsKeepBothVATIDsAndExemptionInStructuredInvoices(t *testing.T) {
	for _, buyer := range []struct{ country, vat, city, zip string }{
		{"AT", "ATU12345675", "Wien", "1010"},
		{"GB", "XI123456782", "Belfast", "BT1 1AA"},
	} {
		t.Run(buyer.vat, func(t *testing.T) {
			ctx := languagestest.Context(t, languages.English)
			c := germanInvoice(models.PartySnapshot{
				VatNo: new("DE111111125"), VatPayer: true, VatMode: models.VatModeVatPayer,
				FullName: new("Anna Muster"), Phone: new("+49 30 1234567"), Email: new("anna@muster.example"),
			}, true)
			c.Client.Country, c.Client.VatNo, c.Client.City, c.Client.Zip, c.Client.Email = &buyer.country, &buyer.vat, &buyer.city, &buyer.zip, new("buyer@example.org")
			c.Details.OrderNumber = new("PO-1")
			c.Lines = []models.DocumentLine{{Name: "Lamp", UnitPrice: numeric.FromInt(100), Quantity: numeric.FromInt(1), VatTreatment: models.VatIntraCommunity}}
			got, err := Calculate(ctx, c)
			if err != nil || got.Total.String() != "100.00" || !got.VatTotal.IsZero() {
				t.Fatalf("total %v VAT %v error %v", got.Total, got.VatTotal, err)
			}
			for key, fields := range map[country.FormatKey][]string{
				xinvoice.FormatXRechnung: {
					"<cbc:CompanyID>DE111111125</cbc:CompanyID>", "<cbc:CompanyID>" + buyer.vat + "</cbc:CompanyID>",
					"<cbc:ID>K</cbc:ID>", "<cbc:TaxExemptionReasonCode>VATEX-EU-IC</cbc:TaxExemptionReasonCode>",
					`<cbc:TaxAmount currencyID="EUR">0.00</cbc:TaxAmount>`, `<cbc:PayableAmount currencyID="EUR">100.00</cbc:PayableAmount>`,
				},
				xinvoice.FormatZUGFeRD: {
					`<ram:ID schemeID="VA">DE111111125</ram:ID>`, `<ram:ID schemeID="VA">` + buyer.vat + `</ram:ID>`,
					"<ram:CategoryCode>K</ram:CategoryCode>", "<ram:ExemptionReasonCode>VATEX-EU-IC</ram:ExemptionReasonCode>",
					`<ram:TaxTotalAmount currencyID="EUR">0.00</ram:TaxTotalAmount>`, "<ram:DuePayableAmount>100.00</ram:DuePayableAmount>",
				},
			} {
				file, err := Export(ctx, c, key)
				if err != nil {
					t.Errorf("%s: %v", key, err)
					continue
				}
				xml := string(file.Data)
				for _, field := range fields {
					if !strings.Contains(xml, field) {
						t.Errorf("%s missing %s", key, field)
					}
				}
			}
		})
	}
}

func TestGermanIntraCommunityNorthernIrelandOnlyForGoodsAfterTransition(t *testing.T) {
	c := germanSale()
	c.Client.Country, c.Client.VatNo = new("GB"), new("XI123456782")
	c.TaxPointDate = &date.Date{Year: 2021, Month: 1, Day: 1}
	if got := c.CrossBorderTreatment(); got != models.VatIntraCommunity {
		t.Errorf("first XI supply got %q", got)
	}
	c.ReverseCharge = true
	if got := c.CrossBorderTreatment(); got != "" {
		t.Errorf("reverse charge got %q", got)
	}
	c.ReverseCharge = false
	c.TaxPointDate = &date.Date{Year: 2020, Month: 12, Day: 31}
	if c.CrossBorderTreatment() == models.VatIntraCommunity {
		t.Error("XI accepted before transition ended")
	}
	c.TaxPointDate = nil
	for _, vat := range []string{"GB123456782", "XI123", "XI123456789", "123456782"} {
		c.Client.VatNo = &vat
		if c.CrossBorderTreatment() == models.VatIntraCommunity {
			t.Errorf("accepted %q for Northern Irish goods", vat)
		}
	}
}

func TestGermanIntraCommunityGoodsRequireASellerVATIDDespiteSteuernummer(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	for _, tc := range []struct {
		id       *string
		eligible bool
	}{{new("DE123456788"), true}, {nil, false}, {new("ATU12345675"), false}, {new("DE123"), false}} {
		c := germanSale()
		c.Supplier.VatNo = tc.id
		c.Client.Country, c.Client.VatNo = new("AT"), new("ATU12345675")
		c.Lines[0].VatTreatment = models.VatIntraCommunity
		inv, err := toGobl(ctx, c)
		if err != nil {
			t.Fatal(err)
		}
		if key := inv.Lines[0].Taxes.Get(tax.CategoryVAT).Key; (key == tax.KeyIntraCommunity) != tc.eligible {
			t.Errorf("seller ID %q got %q", value(tc.id), key)
		}
	}
}
