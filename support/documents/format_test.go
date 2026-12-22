package documents_test

import (
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
	"app/support/documents"
)

func TestMoneyIsFormattedAsEachDocumentLanguageWritesIt(t *testing.T) {
	cases := []struct {
		amount, currency string
		language         models.Language
		want             string
	}{
		{"0.307", "KWD", models.LanguageEnglish, "KWD\u00a00.307"},
		{"12", "KWD", models.LanguageCzech, "12,000\u00a0KWD"},
		{"15.00", "JPY", models.LanguageEnglish, "JP¥15"},
		{"1234567.50", "CZK", models.LanguageCzech, "1\u00a0234\u00a0567,50\u00a0Kč"},
		{"-12.30", "EUR", models.LanguageCzech, "-12,30\u00a0€"},
		{"0", "USD", models.LanguageCzech, "0,00\u00a0US$"},
		{"1234.5", "CZK", models.LanguageSlovak, "1\u00a0234,50\u00a0CZK"},
		{"1234.5", "EUR", models.LanguageSlovak, "1\u00a0234,50\u00a0€"},
		{"1234.5", "CZK", models.LanguageEnglish, "CZK\u00a01,234.50"},
		{"-12.3", "EUR", models.LanguageEnglish, "-€12.30"},
		{"-12.3", "CZK", models.LanguageEnglish, "-CZK\u00a012.30"},
		{"1234567.5", "USD", models.LanguageGerman, "1.234.567,50\u00a0$"},
		{"99.9", "PLN", models.LanguageGerman, "99,90\u00a0PLN"},
	}
	for _, c := range cases {
		if got := documents.FormatMoney(numeric.MustParse(c.amount), c.currency, c.language); got != c.want {
			t.Errorf("%s %s in %s: %q, want %q", c.amount, c.currency, c.language, got, c.want)
		}
	}
}

func TestQuantitiesKeepUpToThreeDecimals(t *testing.T) {
	cases := map[string]string{"12345.6789": "12\u00a0345,679", "2.500": "2,5", "1": "1", "-1.5": "-1,5"}
	for in, want := range cases {
		if got := documents.FormatQuantity(numeric.MustParse(in), models.LanguageCzech); got != want {
			t.Errorf("%s: %q, want %q", in, got, want)
		}
	}
	if got := documents.FormatQuantity(numeric.MustParse("12345.6789"), models.LanguageEnglish); got != "12,345.679" {
		t.Errorf("English: %q", got)
	}
}

func TestThePdfFileName(t *testing.T) {
	number := "FA 7/2026"
	if got := documents.PdfFileName(number, "Žluťoučký kůň, s.r.o.", true); got != "zlutoucky-kun-s-r-o-FA-7-2026.pdf" {
		t.Errorf("with the slug: %q", got)
	}
	if got := documents.PdfFileName("draft", "!!!", true); got != "company-draft.pdf" {
		t.Errorf("a draft: %q", got)
	}
	if got := documents.PdfFileName(number, "Firma", false); got != "FA-7-2026.pdf" {
		t.Errorf("without the slug: %q", got)
	}
}

func TestDocumentsDefaultToEnglish(t *testing.T) {
	t.Parallel()
	ctx := languagestest.Context(t, models.LanguageCzech.Tag())
	for _, lang := range []models.Language{"", "fr"} {
		if documents.TextsFor(ctx, lang).Invoice != "Invoice" || documents.FormatMoney(numeric.FromInt(1), "EUR", lang) != "€1.00" {
			t.Errorf("unexpected document locale %q", lang)
		}
	}
}

func TestEveryPaymentMethodAndSupplierTitleHasALabel(t *testing.T) {
	t.Parallel()
	texts := documents.TextsFor(languagestest.Context(t, languages.English), models.LanguageEnglish)
	for _, method := range models.PaymentMethods {
		if label := texts.Methods[method]; method != models.PaymentMethodCustom && (label == "" || strings.HasPrefix(label, "documents.")) {
			t.Errorf("payment method %s has no label", method)
		}
	}
	for _, title := range models.SupplierTitles {
		if label := texts.SupplierTitles[title]; strings.HasPrefix(label, "documents.") {
			t.Errorf("supplier title %s has no label", title)
		}
	}
}

func TestGermanPaymentReferencesFollowTheIssuer(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	issued, _ := date.Parse("2026-12-01")
	inv := models.Invoice{Language: models.LanguageGerman, Number: new("P1")}
	inv.Supplier.V.Country = new("DE")
	if got := documents.TaxDocumentLine(ctx, inv, issued, new("123")); got != "Steuerbeleg zur am 01.12.2026 erhaltenen Zahlung mit Verwendungszweck 123 zur Vorauszahlungsrechnung Nr. P1." {
		t.Errorf("payment reference: %q", got)
	}
}

func TestPrintedUnitPricesKeepTheirPrecisionWhileTotalsUseCurrencyDigits(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	for _, tc := range []struct {
		language                                    models.Language
		currency, price, total, unitText, totalText string
	}{
		{models.LanguageEnglish, "CZK", "123.456", "246.91", "CZK\u00a0123.456", "CZK\u00a0246.91"},
		{models.LanguageCzech, "JPY", "125.25", "251", "125,25\u00a0JP¥", "251\u00a0JP¥"},
		{models.LanguageGerman, "EUR", "1.00000", "2", "1,00\u00a0€", "2,00\u00a0€"},
	} {
		inv := models.Invoice{Currency: tc.currency, Language: tc.language}
		inv.Lines.V = []models.DocumentLine{{Name: "Service", Quantity: numeric.FromInt(2), UnitPrice: numeric.MustParse(tc.price)}}
		inv.LineSummaries.V = []models.LineSummary{{Base: numeric.MustParse(tc.total), NetUnitPrice: numeric.MustParse(tc.price)}}
		for _, estimate := range []*documents.PageEstimate{nil, {}} {
			inv.Supplier.V.VatPayer = estimate != nil
			page, err := documents.NewInvoicePage(ctx, documents.PageInput{Invoice: inv, LocalCurrency: tc.currency, Estimate: estimate})
			if err != nil {
				t.Fatal(err)
			}
			if row := page.Lines.Rows[0]; row.UnitPrice != tc.unitText || row.Base != tc.totalText {
				t.Errorf("%s printed unit %q and total %q, want %q and %q", tc.currency, row.UnitPrice, row.Base, tc.unitText, tc.totalText)
			}
		}
	}
}
