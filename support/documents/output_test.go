package documents

import (
	"bytes"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/laraveltest"
	"go.laravel.com/numeric"
	"go.laravel.com/view"

	catalogs "app/lang"
	"app/languages"
	"app/languages/languagestest"
	"app/models"
	"app/resources"
)

func TestPrintedAmountsInWords(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		amount   int64
		language models.Language
		want     string
	}{
		{4000, models.LanguageCzech, "Čtyři tisíce EUR"},
		{10, models.LanguageCzech, "Deset EUR"},
		{22, models.LanguageCzech, "Dvacet dvě EUR"},
		{22000, models.LanguageCzech, "Dvacet dva tisíc EUR"},
		{20, models.LanguageEnglish, "Twenty EUR"},
	} {
		if got := AmountInWords(numeric.FromInt(tc.amount), "EUR", tc.language); got != tc.want {
			t.Errorf("%d: %s, want %s", tc.amount, got, tc.want)
		}
	}
}

func TestPrintedBankPaymentCode(t *testing.T) {
	t.Parallel()
	inv := models.Invoice{PaymentMethod: models.PaymentMethodBank, Currency: "CZK", Remaining: numeric.MustParse("12.34"), Number: new("2026-42"), IBAN: new("CZ6508000000192000145399")}
	inv.Supplier.V.Country = new("CZ")
	for kind, want := range map[models.DocumentType]string{models.DocumentTypeInvoice: "Faktura", models.DocumentTypeProforma: "Zaloha"} {
		inv.DocumentType = kind
		code := InvoicePaymentCode(inv, "")
		if code == nil {
			t.Fatal("missing bank payment")
		}
		text := code.Text
		if !strings.Contains(text, "*AM:12.34*CC:CZK*") || !strings.HasSuffix(text, "MSG:"+want+" 2026-42") {
			t.Fatal(text)
		}
		svg, err := QrSvg(text)
		if err != nil || !strings.Contains(string(svg), `<path stroke="#000000" d="M0 0.5h7`) {
			t.Fatalf("missing QR finder pattern: %v", err)
		}
	}
	for _, balance := range []int64{0, -1} {
		inv.Remaining = numeric.FromInt(balance)
		if InvoicePaymentCode(inv, "") != nil {
			t.Errorf("payment requested with balance %d", balance)
		}
	}
	inv.Remaining = numeric.FromInt(1)
	inv.PaymentMethod = models.PaymentMethodCash
	if InvoicePaymentCode(inv, "") != nil {
		t.Fatal("unexpected code for cash")
	}
	inv.PaymentMethod = models.PaymentMethodBank
	inv.IBAN = nil
	if InvoicePaymentCode(inv, "") != nil {
		t.Fatal("payment code without bank")
	}
}

func TestExportInvoiceData(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	issued, err := date.Parse("2026-11-20")
	if err != nil {
		t.Fatal(err)
	}
	c := Calculation{Regime: "CZ", Currency: "CZK", Number: new("2026-42"), IssuedOn: issued, Supplier: models.PartySnapshot{Name: "Seller", Country: new("CZ")}, Client: &models.PartySnapshot{Name: "Buyer", Country: new("CZ")}, Lines: []models.DocumentLine{{Name: "Service", Quantity: numeric.FromInt(1), UnitPrice: numeric.FromInt(30)}}}
	f, err := Export(ctx, c, "isdoc")
	if err != nil || !bytes.Contains(f.Data, []byte("<ID>2026-42</ID>")) {
		t.Fatalf("missing invoice number: %v", err)
	}
}

func TestEveryDesignPrintsItsLabelsInTheDocumentLanguage(t *testing.T) {
	t.Parallel()
	app := laraveltest.New(t, laravel.Options{Env: config.NewEnv(map[string]string{"APP_ENV": "testing"}), Translations: catalogs.Files, Views: resources.Views})
	row := models.AdvanceVatRow{Rate: numeric.FromInt(21), Base: numeric.FromInt(100), Vat: numeric.FromInt(21)}
	inv := models.Invoice{
		Currency: "EUR", PaymentMethod: models.PaymentMethodBank, BankAccountNumber: new("2001234567/2010"), PaymentReference: new("415"),
		Note: new("Returned"), Rounding: numeric.MustParse("0.25"), Status: models.InvoicePaid, ShowAlreadyPaidNote: true,
	}
	inv.Lines.V = []models.DocumentLine{{Name: "Hosting", Quantity: numeric.FromInt(2)}}
	inv.VatRows.V = []models.VatRow{{Rate: numeric.FromInt(21)}}
	inv.Advances.V = []models.InvoiceAdvance{{Number: new("A-1"), VatRows: []models.AdvanceVatRow{row}}}
	inv.VatRowsAfterAdvances = &db.JSON[[]models.AdvanceVatRow]{V: []models.AdvanceVatRow{row}}
	inv.Supplier.V = models.PartySnapshot{Country: new("CZ"), VatPayer: true, VatNo: new("CZ12345679")}
	for _, language := range models.Languages {
		document := languages.In(app.Context(), language.Tag())
		reader := languages.In(app.Context(), languages.English)
		if language == models.LanguageEnglish {
			reader = languages.In(app.Context(), models.LanguageCzech.Tag())
		}
		for index, design := range models.ThemeDesigns {
			inv.Language, inv.Theme, inv.DocumentType = language, design.Value, models.DocumentTypes[index%len(models.DocumentTypes)]
			page, err := NewInvoicePage(reader, PageInput{Invoice: inv, LocalCurrency: "CZK", Appearance: models.DefaultAppearance(1)})
			if err != nil {
				t.Fatal(err)
			}
			rendered, err := view.Render(document, page.View(), page)
			if err != nil {
				t.Fatal(err)
			}
			html := string(rendered)
			if !strings.Contains(html, `<html lang="`+string(language)+`">`) || strings.Contains(html, "documents.") {
				t.Errorf("%s prints another language or a missing label in %s", design.Name, language)
			}
			for _, key := range []string{"customer", "quantity", "unitPrice", "vatRate", "total", "rounding", "advances", "payable", "alreadyPaid"} {
				if label := lang.Get(document, "documents."+key); !strings.Contains(html, ">"+label+"<") {
					t.Errorf("%s in %s lacks %q", design.Name, language, label)
				}
			}
		}
	}
}
