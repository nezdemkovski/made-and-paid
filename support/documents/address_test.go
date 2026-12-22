package documents_test

import (
	"slices"
	"testing"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
	"app/support/documents"
)

func TestPrintedAddressesIncludeBothCountriesOnCrossBorderDocuments(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	for _, tc := range []struct {
		lang                         models.Language
		buyer, issuerName, buyerName string
	}{
		{models.LanguageEnglish, "US", "Germany", "United States"},
		{models.LanguageGerman, "US", "Deutschland", "Vereinigte Staaten"},
		{models.LanguageEnglish, "DE", "", ""},
	} {
		inv := models.Invoice{Language: tc.lang, Currency: "EUR"}
		inv.Supplier.V = models.PartySnapshot{Country: new("DE"), City: new("Berlin")}
		inv.Client.V = models.PartySnapshot{Country: &tc.buyer, Street: new("Main Street")}
		page, err := documents.NewInvoicePage(ctx, documents.PageInput{Invoice: inv, LocalCurrency: "EUR"})
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range []struct {
			got           []string
			line, country string
		}{{page.Supplier.Address, "Berlin", tc.issuerName}, {page.Customer.Address, "Main Street", tc.buyerName}} {
			want := []string{a.line}
			if a.country != "" {
				want = append(want, a.country)
			}
			if !slices.Equal(a.got, want) {
				t.Errorf("got %q, want %q", a.got, want)
			}
		}
	}
}

func TestPrintedIdentifiersFollowEachPartysCountry(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	inv := models.Invoice{Language: models.LanguageCzech, Currency: "CZK"}
	inv.Supplier.V = models.PartySnapshot{Country: new("CZ"), Identities: models.Identities{{Type: "cz-ico", Code: "12345678"}}, VatNo: new("CZ12345678"), VatPayer: true}
	inv.Client.V = models.PartySnapshot{Country: new("DE"), Identities: models.Identities{{Type: "registration", Code: "HRB 123"}}, VatNo: new("DE123456788")}
	page, err := documents.NewInvoicePage(ctx, documents.PageInput{Invoice: inv, LocalCurrency: "CZK"})
	if err != nil {
		t.Fatal(err)
	}
	if page.Supplier.IDs[0].Label != "IČO" || page.Supplier.IDs[1].Label != "DIČ" || page.Customer.IDs[0].Label != "Registrační číslo" || page.Customer.IDs[1].Label != "ID pro DPH" {
		t.Fatalf("supplier %v customer %v", page.Supplier.IDs, page.Customer.IDs)
	}
}

func TestCzechPrintSeparatesForeignPaymentAndTaxIdentifiers(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	inv := models.Invoice{Language: models.LanguageCzech, Currency: "EUR", PaymentReference: new("00123"), PaymentMethod: models.PaymentMethodBank}
	inv.Supplier.V.Country = new("DE")
	inv.Client.V = models.PartySnapshot{Country: new("SK"), VatNo: new("SK1234567890"), Identities: models.Identities{{Type: "sk-dic", Code: "1234567890"}}}
	page, err := documents.NewInvoicePage(ctx, documents.PageInput{Invoice: inv, LocalCurrency: "EUR"})
	if err != nil {
		t.Fatal(err)
	}
	if page.Labels.PaymentReference != "Reference platby" || !slices.Equal(page.Customer.IDs, []documents.Field{{Label: "ID pro DPH", Value: "SK1234567890"}, {Label: "SK DIČ", Value: "1234567890"}}) {
		t.Fatalf("payment %q, customer %v", page.Labels.PaymentReference, page.Customer.IDs)
	}
}
