package documents

import (
	"errors"
	"testing"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pay"
	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
	"app/support/apierr"
	"app/support/tax/country"
	taxdocs "app/support/tax/documents"
	"app/support/tax/regimes"
)

func TestTransferInstructions(t *testing.T) {
	t.Parallel()
	iban, bic, number, clearing := "CZ65 0100 0000 0001 2345 6789", "KOMBCZPP", "123456789", "/0100"
	for _, tc := range []struct {
		name    string
		details Details
		key     cbc.Key
		want    *pay.CreditTransfer
	}{
		{"unspecified bank", Details{}, pay.MeansKeyCreditTransfer, nil},
		{"international account", Details{IBAN: &iban}, pay.MeansKeyCreditTransfer, &pay.CreditTransfer{IBAN: "CZ6501000000000123456789"}},
		{"swift", Details{SwiftBIC: &bic}, pay.MeansKeyCreditTransfer, &pay.CreditTransfer{BIC: "KOMBCZPP"}},
		{"account", Details{BankAccountNumber: &number}, pay.MeansKeyCreditTransfer, &pay.CreditTransfer{Number: "123456789"}},
		{"clearing", Details{BankAccountNumber: &clearing}, pay.MeansKeyCreditTransfer, &pay.CreditTransfer{Clearing: "0100"}},
		{"cash", Details{PaymentMethod: models.PaymentMethodCash, IBAN: &iban}, pay.MeansKeyCash, nil},
		{"custom", Details{PaymentMethod: models.PaymentMethodCustom, BankAccountNumber: &number}, pay.MeansKeyAny, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := toGoblPayment(tc.details, Texts{})
			if err != nil {
				t.Fatal(err)
			}
			if got := p.Instructions.Key; got != tc.key {
				t.Errorf("payment key %s, want %s", got, tc.key)
			}
			accounts := p.Instructions.CreditTransfer
			if tc.want == nil {
				if len(accounts) != 0 {
					t.Errorf("unexpected transfer data: %+v", accounts)
				}
				return
			}
			if len(accounts) != 1 {
				t.Fatalf("expected one transfer, got %d", len(accounts))
			}
			got := accounts[0]
			if got.IBAN != tc.want.IBAN || got.BIC != tc.want.BIC || got.Number != tc.want.Number || got.Clearing != tc.want.Clearing {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestDocumentCountriesAndOrder(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	country, city, order, prefix := "at", "Wien", "PO-39", "sk"
	clientCity := "Praha"
	inv, err := toGobl(ctx, Calculation{
		Regime: "CZ", Currency: "CZK",
		Supplier: models.PartySnapshot{Name: "Supplier", Country: &country, City: &city},
		Client:   &models.PartySnapshot{Name: "Customer", City: &clientCity, VatNo: &prefix},
		Details:  &Details{OrderNumber: &order},
	})
	if err != nil {
		t.Fatal(err)
	}
	if inv.Ordering == nil || inv.Ordering.Code != "PO-39" {
		t.Errorf("order %+v", inv.Ordering)
	}
	if len(inv.Supplier.Addresses) != 1 || len(inv.Customer.Addresses) != 1 {
		t.Fatal("missing supplier or customer address")
	}
	if inv.Supplier.Addresses[0].Country != "AT" || inv.Customer.Addresses[0].Country != "CZ" {
		t.Errorf("wrong countries: supplier %s customer %s", inv.Supplier.Addresses[0].Country, inv.Customer.Addresses[0].Country)
	}
	if id := inv.Customer.TaxID; id == nil || id.Country != "SK" || id.Code != "" {
		t.Errorf("country prefix became an identifier: %+v", id)
	}
}

func TestMixedRatePaymentSplit(t *testing.T) {
	t.Parallel()
	d := numeric.FromInt
	parts, err := SplitPayment("CZK", numeric.MustParse("116.50"), []models.VatRow{
		{Rate: d(21), Base: d(100), Vat: d(21)},
		{Rate: d(12), Base: d(100), Vat: d(12)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(parts) != 2 || parts[0].Rate.String() != "21" || parts[0].Amount.String() != "60.50" || parts[1].Rate.String() != "12" || parts[1].Amount.String() != "56.00" {
		t.Errorf("split: %+v", parts)
	}
}

func TestInvalidPartyFields(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	issued, err := date.Parse("2026-02-01")
	if err != nil {
		t.Fatal(err)
	}
	bad := "CZXYZ"
	for _, both := range []bool{false, true} {
		calc := Calculation{
			Regime: "CZ", Currency: "CZK", IssuedOn: issued, Validate: true,
			Supplier: models.PartySnapshot{Name: "Seller", VatNo: &bad},
			Client:   &models.PartySnapshot{Name: "Customer"},
			Lines:    []models.DocumentLine{{Name: "Service", Quantity: numeric.FromInt(1), UnitPrice: numeric.FromInt(100)}},
		}
		if both {
			calc.Client.VatNo = &bad
		}
		_, err := Calculate(ctx, calc)
		var problem *apierr.Error
		if !errors.As(err, &problem) || problem.Code != "DOCUMENT_INVALID" {
			t.Fatalf("expected document validation error, got %v", err)
		}
		fields, ok := problem.Extra["errors"].(map[string][]string)
		if !ok || len(fields["supplier_vat_no"]) == 0 || (len(fields["client_vat_no"]) > 0) != both {
			t.Errorf("errors: %+v", problem.Extra)
		}
		code, hasCode := problem.Extra["fault"]
		if (both && hasCode) || (!both && code != "SUPPLIER_VAT_ID_INVALID") {
			t.Errorf("unexpected fault: %+v", problem.Extra)
		}
	}
}

func TestLineCleanupPreservesFreeAndUnlabelledItems(t *testing.T) {
	t.Parallel()
	lines := []models.DocumentLine{{}, {Name: "Included support"}, {UnitPrice: numeric.FromInt(25)}}
	got := CleanLines(lines, true)
	if len(got) != 2 || got[0].Name != "Included support" || got[1].UnitPrice.String() != "25" {
		t.Errorf("cleaned lines %+v", got)
	}
}

func TestExportedNoteAndAdvanceKinds(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	inv, err := toGobl(ctx, Calculation{Regime: "CZ", Currency: "CZK", Details: &Details{Note: new("  Delivery by Friday  "), Deposits: numeric.FromInt(100), Paid: numeric.FromInt(25)}})
	if err != nil {
		t.Fatal(err)
	}
	if len(inv.Notes) != 1 || inv.Notes[0].Text != "Delivery by Friday" {
		t.Errorf("notes %+v", inv.Notes)
	}
	if len(inv.Payment.Advances) != 2 {
		t.Fatalf("advances %+v", inv.Payment.Advances)
	}
	for i, kind := range []taxdocs.AdvanceKind{taxdocs.AdvanceDeposit, taxdocs.AdvancePayment} {
		if actual := inv.Payment.Advances[i].Meta[taxdocs.MetaKeyAdvanceKind]; actual != string(kind) {
			t.Errorf("advance %d kind %q, want %q", i, actual, kind)
		}
	}
}

func TestRejectedDocumentWithoutFieldFaults(t *testing.T) {
	t.Parallel()
	err := refused(&taxdocs.RefusedError{Err: errors.New("missing exchange rate")})
	problem, ok := errors.AsType[*apierr.Error](err)
	if !ok || problem.Code != "DOCUMENT_INVALID" {
		t.Fatalf("rejection %v", err)
	}
	fields, ok := problem.Extra["errors"].(map[string][]string)
	if !ok || len(fields["document"]) != 1 || fields["document"][0] != "missing exchange rate" {
		t.Errorf("errors %v", problem.Extra)
	}
}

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

func TestCompaniesCanPriceDocumentsInTheirOwnCurrencyAndUSD(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	issued, _ := date.Parse("2026-11-02")
	for _, code := range models.CompanyCountries {
		local := regimes.Currency(code)
		for _, currency := range []string{local, "USD"} {
			rate := numeric.FromInt(1)
			expected := numeric.FromInt(119)
			if currency != local {
				rate = numeric.FromInt(2)
				expected = numeric.FromInt(238)
			}
			result, err := Calculate(ctx, Calculation{
				IssuedOn: issued, Currency: currency, ExchangeRate: rate,
				Supplier: models.PartySnapshot{Name: "Seller", Country: &code, Identities: registrationOf(code, "12345679")},
				Client:   &models.PartySnapshot{Name: "Customer", Country: &code},
				Type:     models.DocumentTypeInvoice, ChargeVat: true, VatPriceMode: models.VatPriceWithoutVat, Validate: true,
				Lines: []models.DocumentLine{{Name: "Service", Quantity: numeric.MustParse("2.5"), UnitPrice: numeric.FromInt(40), VatRate: numeric.FromInt(19)}},
			})
			if err != nil || result.Total.Cmp(numeric.FromInt(119)) != 0 || result.TotalLocal.Cmp(expected) != 0 {
				t.Errorf("%s %s to %s: total %s local %s, expected 119 and %s, error %v", code, currency, local, result.Total, result.TotalLocal, expected, err)
			}
		}
	}
}

func registrationOf(code, number string) models.Identities {
	t, _ := country.RegistrationType(code)
	return models.Identities{{Type: t.Key, Code: number}}
}

func TestOnlyTheIssuersRegistrationIsTypedAsACzechICO(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	inv, err := toGobl(ctx, Calculation{
		Regime: "CZ", Currency: "CZK",
		Supplier: models.PartySnapshot{Name: "Seller", Country: new("CZ"), Identities: registrationOf("CZ", "12345679")},
		Client: &models.PartySnapshot{Name: "Kunde", Country: new("DE"), Identities: models.Identities{
			{Type: "registration", Code: "HRB 123"}, {Type: "local-tax-number", Code: "12/345/67890"},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	supplier, customer := inv.Supplier.Identities, inv.Customer.Identities
	if len(supplier) != 1 || supplier[0].Type != "ICO" || supplier[0].Scope != org.IdentityScopeLegal {
		t.Fatalf("supplier identities %+v", supplier)
	}
	if len(customer) != 1 || customer[0].Type != "" || customer[0].Scope != org.IdentityScopeLegal || customer[0].Code != "HRB 123" {
		t.Fatalf("customer identities %+v", customer)
	}
}
