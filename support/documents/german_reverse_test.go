package documents

import (
	"strings"
	"testing"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
	"app/support/tax/countries/de/xinvoice"
	"app/support/tax/country"
)

func TestGermanEUReverseChargeRetainsBothVATIDsAndRecipientLiability(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	makeInvoice := func() Calculation {
		c := germanInvoice(models.PartySnapshot{VatNo: new("DE111111125"), VatPayer: true, VatMode: models.VatModeVatPayer, FullName: new("Anna Muster"), Phone: new("+49 30 1234567"), Email: new("anna@muster.example")}, true)
		c.Client.Country, c.Client.VatNo, c.Client.City, c.Client.Zip, c.Client.Email = new("AT"), new("ATU12345675"), new("Wien"), new("1010"), new("office@kunde.example")
		c.Details.OrderNumber = new("PO-1")
		c.ReverseCharge = true
		return c
	}
	for key, fields := range map[country.FormatKey][]string{
		xinvoice.FormatXRechnung: {"<cbc:CompanyID>DE111111125</cbc:CompanyID>", "<cbc:CompanyID>ATU12345675</cbc:CompanyID>", "<cbc:ID>AE</cbc:ID>", `<cbc:TaxAmount currencyID="EUR">0.00</cbc:TaxAmount>`, `<cbc:PayableAmount currencyID="EUR">1800.00</cbc:PayableAmount>`, "<cbc:TaxExemptionReason>Reverse Charge"},
		xinvoice.FormatZUGFeRD:   {`<ram:ID schemeID="VA">DE111111125</ram:ID>`, `<ram:ID schemeID="VA">ATU12345675</ram:ID>`, "<ram:CategoryCode>AE</ram:CategoryCode>", `<ram:TaxTotalAmount currencyID="EUR">0.00</ram:TaxTotalAmount>`, "<ram:DuePayableAmount>1800.00</ram:DuePayableAmount>", "<ram:ExemptionReason>Reverse Charge"},
	} {
		file, err := Export(ctx, makeInvoice(), key)
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		for _, field := range fields {
			if !strings.Contains(string(file.Data), field) {
				t.Errorf("%s missing %s", key, field)
			}
		}
	}
}
