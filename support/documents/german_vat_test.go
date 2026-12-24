package documents

import (
	"testing"

	"github.com/invopop/gobl/tax"
	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
)

func germanSale() Calculation {
	return Calculation{
		IssuedOn: date.Date{Year: 2026, Month: 12, Day: 8}, Currency: "EUR", ChargeVat: true, Type: models.DocumentTypeInvoice,
		Supplier: models.PartySnapshot{Name: "Seller", Country: new("DE"), VatPayer: true, VatNo: new("DE111111125"), Identities: models.Identities{{Type: "de-tax-number", Code: "2181508150"}}},
		Client:   &models.PartySnapshot{Name: "Buyer", Country: new("DE")},
		Lines:    []models.DocumentLine{{Name: "Item", Quantity: numeric.FromInt(1), UnitPrice: numeric.FromInt(100)}},
	}
}

func TestGermanZeroRateRequiresExplicitGoodsTreatment(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	for _, tc := range []struct {
		country, id string
		treatment   models.VatTreatment
		want        string
	}{
		{"AT", "ATU12345675", "", ""},
		{"AT", "ATU12345675", models.VatIntraCommunity, "intra-community"},
		{"AT", "DE111111125", models.VatIntraCommunity, ""},
		{"AT", "GB123456789", models.VatIntraCommunity, ""},
		{"AT", "", models.VatIntraCommunity, ""},
		{"US", "", "", ""},
		{"US", "", models.VatExport, "export"},
		{"US", "", models.VatIntraCommunity, ""},
	} {
		c := germanSale()
		c.Client.Country, c.Client.VatNo = &tc.country, &tc.id
		c.Lines[0].VatTreatment = tc.treatment
		inv, err := toGobl(ctx, c)
		if err != nil {
			t.Fatal(err)
		}
		if got := inv.Lines[0].Taxes.Get(tax.CategoryVAT).Key; string(got) != tc.want {
			t.Errorf("%+v got %s", tc, got)
		}
	}
}

func TestGermanVATUsesCentsAtBothRates(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	for _, tc := range []struct {
		price      string
		rate       int
		vat, total string
	}{
		{"0.49", 19, "0.09", "0.58"},
		{"0.50", 19, "0.10", "0.60"},
		{"0.50", 7, "0.04", "0.54"},
		{"100", 7, "7.00", "107.00"},
	} {
		c := germanSale()
		c.Validate = true
		c.Lines[0].UnitPrice = numeric.MustParse(tc.price)
		c.Lines[0].VatRate = numeric.FromInt(int64(tc.rate))
		got, err := Calculate(ctx, c)
		if err != nil || got.VatTotal.String() != tc.vat || got.Total.String() != tc.total {
			t.Errorf("%+v got VAT %s total %s err %v", tc, got.VatTotal, got.Total, err)
		}
	}
}

func TestGermanPrintedExemptionMatchesTheSelectedGoods(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	c := germanSale()
	inv := models.Invoice{Language: models.LanguageGerman, Currency: c.Currency, IssuedOn: c.IssuedOn}
	inv.Supplier.V = c.Supplier
	inv.Client.V = *c.Client
	inv.Lines.V = c.Lines
	for _, tc := range []struct {
		country, number string
		treatment       models.VatTreatment
		reverse         bool
		want            string
	}{
		{"AT", "ATU12345675", "", false, ""},
		{"AT", "ATU12345675", models.VatIntraCommunity, false, "Steuerfreie innergemeinschaftliche Lieferung (Art. 138 der Richtlinie 2006/112/EG)."},
		{"US", "", models.VatExport, false, "Steuerfreie Ausfuhrlieferung (§ 4 Nr. 1 Buchst. a UStG)."},
		{"AT", "ATU12345675", "", true, "Steuerschuldnerschaft des Leistungsempfängers (Reverse Charge)."},
	} {
		inv.Client.V.Country, inv.Client.V.VatNo = &tc.country, &tc.number
		inv.Lines.V[0].VatTreatment = tc.treatment
		inv.TransferredTaxLiability = tc.reverse
		page, err := NewInvoicePage(ctx, PageInput{Invoice: inv, LocalCurrency: "EUR"})
		if err != nil || page.ReverseCharge != tc.want {
			t.Errorf("%+v note %q error %v", tc, page.ReverseCharge, err)
		}
	}
}

func TestGermanInvoiceKeepsTheBuyersRegistrationSeparateFromItsLocalTaxNumber(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	c := germanSale()
	c.Client.Country = new("AT")
	c.Client.Identities = models.Identities{{Type: "registration", Code: "FN 12345a"}, {Type: "local-tax-number", Code: "12/345/6789"}}
	inv, err := toGobl(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if ids := inv.Customer.Identities; len(ids) != 1 || ids[0].Code != "FN 12345a" {
		t.Fatalf("buyer identities %+v", ids)
	}
}

func TestGermanReverseChargeServiceKeepsTheNetAmount(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	c := germanSale()
	c.Client.Country, c.Client.VatNo = new("AT"), new("ATU12345675")
	c.ReverseCharge = true
	c.Lines[0].Name = "Service"
	inv, err := toGobl(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if got := inv.Lines[0].Taxes.Get(tax.CategoryVAT).Key; got != tax.KeyReverseCharge {
		t.Fatalf("VAT key %s", got)
	}
	got, err := Calculate(ctx, c)
	if err != nil || !got.VatTotal.IsZero() || got.Total.String() != "100.00" {
		t.Fatalf("VAT %s total %s err %v", got.VatTotal, got.Total, err)
	}
}

func TestGermanPrintKeepsBothExemptionsRegardlessOfLineOrder(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	c := germanSale()
	inv := models.Invoice{Language: models.LanguageGerman, Currency: c.Currency, IssuedOn: c.IssuedOn}
	inv.Supplier.V = c.Supplier
	inv.Client.V = *c.Client
	inv.Client.V.Country, inv.Client.V.VatNo = new("AT"), new("ATU12345675")
	a, b := c.Lines[0], c.Lines[0]
	a.VatTreatment, b.VatTreatment = models.VatExport, models.VatIntraCommunity
	for _, lines := range [][]models.DocumentLine{{a, b}, {b, a}} {
		inv.Lines.V = lines
		page, err := NewInvoicePage(ctx, PageInput{Invoice: inv, LocalCurrency: "EUR"})
		if err != nil || page.ReverseCharge != "Steuerfreie innergemeinschaftliche Lieferung (Art. 138 der Richtlinie 2006/112/EG). Steuerfreie Ausfuhrlieferung (§ 4 Nr. 1 Buchst. a UStG)." {
			t.Fatalf("note %q error %v", page.ReverseCharge, err)
		}
	}
}
