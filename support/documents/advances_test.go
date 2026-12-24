package documents

import (
	"errors"
	"testing"

	"go.laravel.com/numeric"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
	"app/support/tax/countries/cz/localcurrency"
	taxdocs "app/support/tax/documents"
)

func TestDomesticAdvanceKeepsInvoiceVATWithoutConversion(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	c := Calculation{Regime: "CZ", Currency: "CZK", ChargeVat: true, Lines: []models.DocumentLine{{Name: "Service", Quantity: numeric.FromInt(1), UnitPrice: numeric.FromInt(200), VatRate: numeric.FromInt(21)}}}
	inv, err := toGobl(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	opts, err := taxOptions(c)
	if err != nil {
		t.Fatal(err)
	}
	calc, err := taxdocs.CalculateOwned(inv, opts)
	if err != nil {
		t.Fatal(err)
	}
	advances, err := taxAdvances([]models.InvoiceAdvance{{Total: numeric.FromInt(121), VatRows: []models.AdvanceVatRow{{Rate: numeric.FromInt(21), Base: numeric.FromInt(100), Vat: numeric.FromInt(21), BaseLocal: numeric.FromInt(100), VatLocal: numeric.FromInt(21)}}}})
	if err != nil {
		t.Fatal(err)
	}
	balance, err := balancesAfterAdvances(calc, advances, opts.LocalCurrency)
	if err != nil {
		t.Fatal(err)
	}
	if len(balance.local) != 0 || len(balance.doc) != 1 || balance.doc[0].Base.String() != "100.00" || balance.doc[0].VAT.String() != "21.00" {
		t.Errorf("domestic advance balance %+v", balance)
	}
}

func TestForeignAdvanceWithoutACountryAdapterDeductsTheRecordedLocalAmounts(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	d := numeric.FromInt
	c := Calculation{Regime: "DE", Currency: "USD", ExchangeRate: d(2), ChargeVat: true,
		Supplier: models.PartySnapshot{Name: "Seller", Country: new("DE")},
		Lines:    []models.DocumentLine{{Name: "Service", Quantity: d(1), UnitPrice: d(100), VatRate: d(19)}},
		Advances: []models.InvoiceAdvance{{Total: numeric.MustParse("47.60"), ExchangeRate: numeric.MustParse("1.5"), VatRows: []models.AdvanceVatRow{{
			Rate: d(19), Base: d(40), Vat: numeric.MustParse("7.60"), BaseLocal: d(60), VatLocal: numeric.MustParse("11.40"),
		}}}}}
	totals, err := Calculate(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(totals.VatRowsAfterAdvances) != 1 {
		t.Fatalf("VAT after advances %+v", totals.VatRowsAfterAdvances)
	}
	r := totals.VatRowsAfterAdvances[0]
	if r.Base.String() != "60.00" || r.Vat.String() != "11.40" || r.BaseLocal.String() != "140.00" || r.VatLocal.String() != "26.60" {
		t.Fatalf("USD and EUR balances %+v", r)
	}
}

func TestPartialRefundRequiresTheOriginalAdvanceRate(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	d := numeric.FromInt
	c := Calculation{Regime: "CZ", Currency: "EUR", ExchangeRate: d(25), ChargeVat: true,
		Supplier: models.PartySnapshot{Name: "Seller", Country: new("CZ")},
		Lines:    []models.DocumentLine{{Name: "Service", Quantity: d(1), UnitPrice: d(50), VatRate: d(21)}},
		Advances: []models.InvoiceAdvance{{Total: d(121), ExchangeRate: d(24), VatRows: []models.AdvanceVatRow{{
			Rate: d(21), Base: d(100), Vat: d(21), BaseLocal: d(2400), VatLocal: d(504),
		}}}}}
	totals, err := Calculate(ctx, c)
	if err != nil || len(totals.VatRowsAfterAdvances) != 1 || totals.VatRowsAfterAdvances[0].BaseLocal.String() != "-1200.00" {
		t.Fatalf("original advance rate: %+v, %v", totals.VatRowsAfterAdvances, err)
	}
	c.Advances[0].ExchangeRate = numeric.Decimal{}
	totals, err = Calculate(ctx, c)
	if !errors.Is(err, localcurrency.ErrNoExchangeRate) || totals.VatRowsAfterAdvances != nil {
		t.Fatalf("missing advance rate: %+v, %v", totals, err)
	}
}

func TestAnUnrepresentableAdvanceRejectsTheEntireBatch(t *testing.T) {
	t.Parallel()
	d := numeric.FromInt
	valid := models.InvoiceAdvance{Total: d(121), ExchangeRate: d(25), VatRows: []models.AdvanceVatRow{{
		Rate: d(21), Base: d(100), Vat: d(21), BaseLocal: d(2500), VatLocal: d(525),
	}}}
	overflow := numeric.MustParse("1000000000000000000")
	const amount = "money: amount 1000000000000000000: amount '1000000000000000000' has too many digits (19), maximum is 18"
	const rate = "money: rate 1000000000000000000: amount '1000000000000000000' has too many digits (19), maximum is 18"
	for _, tc := range []struct {
		name  string
		field func(*models.InvoiceAdvance) *numeric.Decimal
		want  string
	}{
		{"total", func(a *models.InvoiceAdvance) *numeric.Decimal { return &a.Total }, amount},
		{"exchange rate", func(a *models.InvoiceAdvance) *numeric.Decimal { return &a.ExchangeRate }, amount},
		{"VAT rate", func(a *models.InvoiceAdvance) *numeric.Decimal { return &a.VatRows[0].Rate }, rate},
		{"local VAT", func(a *models.InvoiceAdvance) *numeric.Decimal { return &a.VatRows[0].VatLocal }, amount},
	} {
		t.Run(tc.name, func(t *testing.T) {
			invalid := valid
			invalid.VatRows = []models.AdvanceVatRow{valid.VatRows[0]}
			*tc.field(&invalid) = overflow
			got, err := taxAdvances([]models.InvoiceAdvance{valid, invalid})
			if got != nil || err == nil || err.Error() != tc.want {
				t.Fatalf("advances %+v, error %v", got, err)
			}
		})
	}
}
