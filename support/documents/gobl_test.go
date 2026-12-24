package documents_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
	"app/support/documents"
)

func TestACorrectionIsACreditOrDebitNoteNamingTheCorrectedInvoice(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	issued, _ := date.Parse("2024-10-07")
	number, reason := "2024-0001", " Sleva po reklamaci "
	tests := []struct {
		name  string
		price string
		want  string
	}{
		{"lower", "-1000", "credit-note"},
		{"higher", "1000", "debit-note"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			req, err := documents.NewRequest(ctx, documents.Calculation{
				IssuedOn: issued, Currency: "CZK", Supplier: payer, Type: models.DocumentTypeCorrection, ChargeVat: true,
				VatPriceMode: models.VatPriceWithoutVat,
				Lines:        []models.DocumentLine{{Name: "Oprava", Quantity: numeric.FromInt(1), UnitPrice: numeric.MustParse(tt.price), VatRate: numeric.FromInt(21)}},
				Corrects:     &documents.Corrected{Number: &number, IssuedOn: issued, Reason: &reason},
			})
			if err != nil {
				t.Fatal(err)
			}
			var inv struct {
				Type      string `json:"type"`
				Preceding []struct {
					Code      string `json:"code"`
					IssueDate string `json:"issue_date"`
					Reason    string `json:"reason"`
				} `json:"preceding"`
			}
			if err := json.Unmarshal(req.Invoice, &inv); err != nil {
				t.Fatal(err)
			}
			if inv.Type != tt.want || len(inv.Preceding) != 1 || inv.Preceding[0].Code != number || inv.Preceding[0].IssueDate != "2024-10-07" || inv.Preceding[0].Reason != "Sleva po reklamaci" {
				t.Fatalf("got %+v", inv)
			}
			if _, err := documents.Calculate(ctx, documents.Calculation{
				IssuedOn: issued, Currency: "CZK", Supplier: payer, Type: models.DocumentTypeCorrection, ChargeVat: true, VatPriceMode: models.VatPriceWithoutVat,
				Lines:    []models.DocumentLine{{Name: "Oprava", Quantity: numeric.FromInt(1), UnitPrice: numeric.MustParse(tt.price), VatRate: numeric.FromInt(21)}},
				Corrects: &documents.Corrected{Number: &number, IssuedOn: issued, Reason: &reason}, Validate: true,
			}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestTheAdvanceRowsAreWrittenInTheDocumentsLanguage(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	issued, _ := date.Parse("2026-11-02")
	tests := []struct {
		language          models.Language
		deposit, deposits string
		paid              string
	}{
		{models.LanguageCzech, "Záloha", "Zálohy", "Uhrazeno"},
		{models.LanguageEnglish, "Advance payment", "Advance payments", "Paid"},
		{models.LanguageGerman, "Anzahlung", "Anzahlungen", "Bezahlt"},
	}
	for _, tt := range tests {
		t.Run(string(tt.language), func(t *testing.T) {
			t.Parallel()
			calc := documents.Calculation{
				IssuedOn: issued, Language: tt.language, Currency: "CZK", Supplier: payer, ChargeVat: true, VatPriceMode: models.VatPriceWithoutVat,
				Lines:    []models.DocumentLine{{Name: "Záloha na projekt", Quantity: numeric.FromInt(1), UnitPrice: numeric.FromInt(5000), VatRate: numeric.FromInt(21)}},
				Advances: []models.InvoiceAdvance{{Total: numeric.FromInt(1000)}},
			}
			if got := advanceDescriptions(ctx, t, calc); len(got) != 1 || got[0] != tt.deposit {
				t.Errorf("the deduction is described %v, want %q", got, tt.deposit)
			}
			calc.Advances = nil
			calc.Details = &documents.Details{Deposits: numeric.FromInt(1000), Paid: numeric.FromInt(200)}
			if got := advanceDescriptions(ctx, t, calc); len(got) != 2 || got[0] != tt.deposits || got[1] != tt.paid {
				t.Errorf("the export's advances are described %v, want %q and %q", got, tt.deposits, tt.paid)
			}
		})
	}
}

func advanceDescriptions(ctx context.Context, t *testing.T, calc documents.Calculation) []string {
	t.Helper()
	req, err := documents.NewRequest(ctx, calc)
	if err != nil {
		t.Fatal(err)
	}
	var inv struct {
		Payment struct {
			Advances []struct {
				Description string `json:"description"`
			} `json:"advances"`
		} `json:"payment"`
	}
	if err := json.Unmarshal(req.Invoice, &inv); err != nil {
		t.Fatal(err)
	}
	out := []string{}
	for _, a := range inv.Payment.Advances {
		out = append(out, a.Description)
	}
	return out
}

func TestCzechZeroRatesRequireExplicitExemptionAndEligibleBuyer(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	issued, _ := date.Parse("2026-11-02")
	tests := []struct {
		name, country, vatNo string
		treatment            models.VatTreatment
		want                 string
	}{
		{"exempt residential rent", "CZ", "", models.VatExemptWithoutDeduction, "exempt"},
		{"an EU buyer with a VAT number", "DE", "DE123456788", models.VatIntraCommunity, "intra-community"},
		{"Northern Irish goods", "GB", "XI123456789", models.VatIntraCommunity, "intra-community"},
		{"Great Britain goods", "GB", "", models.VatExport, "export"},
		{"an EU buyer without one", "DE", "", models.VatIntraCommunity, ""},
		{"a buyer outside the EU", "US", "", models.VatExport, "export"},
		{"a domestic buyer", "CZ", "CZ24680133", models.VatIntraCommunity, ""},
		{"goods retained in Prague", "DE", "DE123456788", "", ""},
		{"US customer without export evidence", "US", "", "", ""},
		{"EU customer with incompatible treatment", "DE", "DE123456788", models.VatExport, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			calc := documents.Calculation{
				IssuedOn: issued, Currency: "CZK", Supplier: payer, ChargeVat: true, VatPriceMode: models.VatPriceWithoutVat, Validate: true,
				Client: &models.PartySnapshot{Name: "Odběratel", Country: ptr(tt.country), VatNo: ptr(tt.vatNo)},
				Lines: []models.DocumentLine{
					{Name: "Zboží", Quantity: numeric.FromInt(1), UnitPrice: numeric.FromInt(1000), VatRate: numeric.FromInt(0), VatTreatment: tt.treatment},
					{Name: "Služba", Quantity: numeric.FromInt(1), UnitPrice: numeric.FromInt(100), VatRate: numeric.FromInt(21)},
				},
			}
			if tt.want == "intra-community" || tt.want == "export" {
				if calc.CrossBorderTreatment() != tt.treatment {
					t.Fatalf("expected %s", tt.want)
				}
			}
			req, err := documents.NewRequest(ctx, calc)
			if err != nil {
				t.Fatal(err)
			}
			var inv struct {
				Lines []struct {
					Taxes []struct {
						Key     string `json:"key"`
						Percent string `json:"percent"`
					} `json:"taxes"`
				} `json:"lines"`
			}
			if err := json.Unmarshal(req.Invoice, &inv); err != nil {
				t.Fatal(err)
			}
			if got := inv.Lines[0].Taxes[0]; got.Key != tt.want || (tt.want == "") != (got.Percent == "0%") || inv.Lines[1].Taxes[0].Percent != "21%" {
				t.Fatalf("taxes %+v", inv.Lines)
			}
			totals, err := documents.Calculate(ctx, calc)
			if err != nil {
				t.Fatal(err)
			}
			if len(totals.VatRows) != 2 || totals.VatRows[0].Rate.String() != "0" || totals.VatRows[0].Base.String() != "1000.00" || totals.Total.String() != "1121.00" {
				t.Fatalf("totals %+v", totals)
			}
		})
	}
}

func TestLocalVATConvertsTheDifferenceAtTheFinalInvoiceRate(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	issued, _ := date.Parse("2026-11-02")
	calc := documents.Calculation{
		IssuedOn: issued, Currency: "EUR", ExchangeRate: numeric.FromInt(25), Supplier: payer, ChargeVat: true, VatPriceMode: models.VatPriceWithoutVat,
		Lines: []models.DocumentLine{{Name: "Projekt", Quantity: numeric.FromInt(1), UnitPrice: numeric.FromInt(1000), VatRate: numeric.FromInt(21)}},
		Advances: []models.InvoiceAdvance{{Total: numeric.FromInt(484), ExchangeRate: numeric.FromInt(24), VatRows: []models.AdvanceVatRow{{
			Rate: numeric.FromInt(21), Base: numeric.FromInt(400), Vat: numeric.FromInt(84),
			BaseLocal: numeric.FromInt(9600), VatLocal: numeric.FromInt(2016),
		}}}},
	}
	totals, err := documents.Calculate(ctx, calc)
	if err != nil {
		t.Fatal(err)
	}
	if len(totals.VatRowsAfterAdvances) != 1 {
		t.Fatalf("rows %+v", totals.VatRowsAfterAdvances)
	}
	r := totals.VatRowsAfterAdvances[0]
	if got := fmt.Sprint(r.Base, r.Vat, r.BaseLocal, r.VatLocal); got != "600.00 126.00 15000.00 3150.00" {
		t.Fatalf("after advances %s", got)
	}

	calc.Currency, calc.ExchangeRate = "CZK", numeric.Decimal{}
	calc.Advances[0].VatRows[0].BaseLocal, calc.Advances[0].VatRows[0].VatLocal = numeric.FromInt(400), numeric.FromInt(84)
	if totals, err = documents.Calculate(ctx, calc); err != nil {
		t.Fatal(err)
	}
	if r := totals.VatRowsAfterAdvances[0]; fmt.Sprint(r.Base, r.Vat, r.BaseLocal, r.VatLocal) != "600.00 126.00 600.00 126.00" {
		t.Fatalf("after advances in CZK %+v", r)
	}
}

func TestForeignRefundUsesTheRatesOfTheAdvancesThatExceededThePrice(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	issued, _ := date.Parse("2026-12-13")
	for _, tt := range []struct {
		name      string
		price     int64
		base, vat string
	}{
		{"amount still due", 800, "5200.00", "1092.00"},
		{"exactly covered", 600, "0.00", "0.00"},
		{"part of the last advance", 550, "-1250.00", "-262.50"},
		{"all of the last advance and part of the first", 300, "-7400.00", "-1554.00"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			calc := documents.Calculation{
				IssuedOn: issued, Currency: "EUR", ExchangeRate: numeric.FromInt(26), Supplier: payer, ChargeVat: true, VatPriceMode: models.VatPriceWithoutVat,
				Lines: []models.DocumentLine{{Name: "Service", Quantity: numeric.FromInt(1), UnitPrice: numeric.FromInt(tt.price), VatRate: numeric.FromInt(21)}},
				Advances: []models.InvoiceAdvance{
					{Total: numeric.FromInt(484), ExchangeRate: numeric.FromInt(24), VatRows: []models.AdvanceVatRow{{
						Rate: numeric.FromInt(21), Base: numeric.FromInt(400), Vat: numeric.FromInt(84),
						BaseLocal: numeric.FromInt(9600), VatLocal: numeric.FromInt(2016),
					}}},
					{Total: numeric.FromInt(242), ExchangeRate: numeric.FromInt(25), VatRows: []models.AdvanceVatRow{{
						Rate: numeric.FromInt(21), Base: numeric.FromInt(200), Vat: numeric.FromInt(42),
						BaseLocal: numeric.FromInt(5000), VatLocal: numeric.FromInt(1050),
					}}},
				},
			}
			totals, err := documents.Calculate(ctx, calc)
			if err != nil {
				t.Fatal(err)
			}
			row := totals.VatRowsAfterAdvances[0]
			if row.BaseLocal.String() != tt.base || row.VatLocal.String() != tt.vat {
				t.Fatalf("local base and tax %s %s, want %s %s", row.BaseLocal, row.VatLocal, tt.base, tt.vat)
			}
		})
	}
}

func TestPrintedPaymentReferencesFollowTheIssuer(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	issued, _ := date.Parse("2026-12-01")
	for _, tc := range []struct{ country, label, reference string }{
		{"CZ", "Variable symbol", "with VS 00123"},
		{"DE", "Payment reference", "with payment reference 00123"},
	} {
		inv := models.Invoice{Language: models.LanguageEnglish, Number: new("P1"), PaymentReference: new("00123"), Currency: "EUR", PaymentMethod: models.PaymentMethodBank}
		inv.Supplier.V.Country = &tc.country
		page, err := documents.NewInvoicePage(ctx, documents.PageInput{Invoice: inv, LocalCurrency: "EUR"})
		if err != nil {
			t.Fatal(err)
		}
		if page.Labels.PaymentReference != tc.label || page.Payment[0].Label != tc.label || page.Payment[0].Value != "00123" {
			t.Errorf("%s: %+v", tc.country, page.Payment)
		}
		if got := documents.TaxDocumentLine(ctx, inv, issued, inv.PaymentReference); got != "Tax document for the payment received on 01/12/2026 "+tc.reference+" for proforma invoice No. P1." {
			t.Errorf("%s: %q", tc.country, got)
		}
		if got := documents.TaxDocumentLine(ctx, inv, issued, nil); got != "Tax document for the payment received on 01/12/2026 for proforma invoice No. P1." {
			t.Errorf("%s: %q", tc.country, got)
		}
	}
}

func TestUKGoodsUseTheSupplyDateAtTheEndOfTransition(t *testing.T) {
	issued, _ := date.Parse("2021-01-03")
	supplied, _ := date.Parse("2020-12-31")
	c := documents.Calculation{Regime: "CZ", IssuedOn: issued, Client: &models.PartySnapshot{Country: ptr("GB"), VatNo: ptr("GB123456789")}}
	if c.CrossBorderTreatment() != models.VatExport {
		t.Fatal("Expected export after transition")
	}
	c.TaxPointDate = &supplied
	if c.CrossBorderTreatment() != models.VatIntraCommunity {
		t.Fatal("Expected intra-community supply during transition")
	}
}
