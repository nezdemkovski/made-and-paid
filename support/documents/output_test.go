package documents

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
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
	inv := models.Invoice{PaymentMethod: models.PaymentMethodBank, Currency: "CZK", Remaining: numeric.MustParse("12.34"), Number: new("2026-42"), IBAN: new("CZ6501000000000123456789")}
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

func TestEveryDocumentLanguageHasEveryPrintedText(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	for _, language := range models.Languages {
		for _, variableSymbol := range []bool{true, false} {
			texts := textsFor(ctx, language.Tag(), variableSymbol)
			printed := []string{texts.message(texts.referencePhrase)}
			fields := reflect.ValueOf(texts)
			for i := range fields.NumField() {
				switch field := fields.Field(i); field.Kind() {
				case reflect.String:
					if fields.Type().Field(i).IsExported() {
						printed = append(printed, field.String())
					}
				case reflect.Map:
					for _, key := range field.MapKeys() {
						printed = append(printed, field.MapIndex(key).String())
					}
				}
			}
			for _, text := range printed {
				if text == "" || strings.HasPrefix(text, "documents.") {
					t.Errorf("%s prints %q", language, text)
				}
			}
		}
	}
}
