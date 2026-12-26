package documents_test

import (
	"slices"
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
	"app/support/documents"
)

func printedPage(t *testing.T, input documents.PageInput) documents.InvoicePage {
	t.Helper()
	ctx := languagestest.Context(t, languages.English)
	page, err := documents.NewInvoicePage(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	return page
}

func TestPrintedPaymentInstructions(t *testing.T) {
	t.Parallel()
	const account = "19-2000145399/0800"
	const iban = "CZ6508000000192000145399"
	const swift = "GIBACZPX"
	for _, tc := range []struct {
		name              string
		configure         func(*documents.PageInput)
		raw               string
		international, qr bool
	}{
		{"domestic", func(*documents.PageInput) {}, account, false, true},
		{"QR disabled", func(p *documents.PageInput) { p.Appearance.ShowQr = false }, account, false, false},
		{"foreign", func(p *documents.PageInput) { p.Invoice.Currency = "EUR" }, account, true, true},
		{"always show IBAN", func(p *documents.PageInput) { p.Invoice.IbanVisibility = models.IbanAlways }, account, true, true},
		{"IBAN only", func(p *documents.PageInput) { p.Invoice.BankAccountNumber = nil }, iban, true, true},
		{"cash", func(p *documents.PageInput) { p.Invoice.PaymentMethod = models.PaymentMethodCash }, "", false, false},
		{"hidden bank", func(p *documents.PageInput) { p.Invoice.HideBankAccount = true }, "", false, false},
		{"estimate", func(p *documents.PageInput) { p.Estimate = &documents.PageEstimate{} }, "", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inv := models.Invoice{
				Language: models.LanguageEnglish, PaymentMethod: models.PaymentMethodBank, Currency: "CZK",
				DocumentType: models.DocumentTypeInvoice, Remaining: numeric.FromInt(100),
				BankAccountNumber: new(account), IBAN: new(iban), SwiftBIC: new(swift), IbanVisibility: models.IbanAutomatically,
			}
			inv.Supplier.V.Country = new("CZ")
			input := documents.PageInput{LocalCurrency: "CZK", Invoice: inv, Appearance: models.DefaultAppearance(1)}
			tc.configure(&input)
			p := printedPage(t, input)
			if p.Raw.BankAccount != tc.raw || strings.HasPrefix(string(p.QrSvg), "<svg ") != tc.qr {
				t.Errorf("payment account %q, QR present %t", p.Raw.BankAccount, p.QrSvg != "")
			}
			for field, want := range map[documents.Field]bool{
				{Label: "Bank account", Value: account}: tc.raw == account,
				{Label: "IBAN", Value: iban}:            tc.international,
				{Label: "SWIFT", Value: swift}:          tc.international,
			} {
				if slices.Contains(p.Payment, field) != want {
					t.Errorf("expected %q visible %t in %v", field.Label, want, p.Payment)
				}
			}
		})
	}
}

func TestPrintedDates(t *testing.T) {
	t.Parallel()
	day := func(raw string) date.Date {
		t.Helper()
		d, err := date.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	issue := documents.Field{Label: "Issue date", Value: "02/10/2026", Wide: true}
	tax := documents.Field{Label: "Taxable supply date", Value: "01/10/2026", Wide: true}
	due := documents.Field{Label: "Due date", Value: "16/10/2026", Wide: true}
	paid := documents.Field{Label: "Payment received on", Value: "04/10/2026", Wide: true}
	expiry := documents.Field{Label: "Valid until", Value: "30/10/2026", Wide: true}
	for _, tc := range []struct {
		name     string
		kind     models.DocumentType
		payer    bool
		estimate *documents.PageEstimate
		dates    []documents.Field
	}{
		{"invoice", models.DocumentTypeInvoice, true, nil, []documents.Field{issue, tax, due}},
		{"nonpayer", models.DocumentTypeInvoice, false, nil, []documents.Field{issue, due}},
		{"proforma", models.DocumentTypeProforma, true, nil, []documents.Field{issue, due}},
		{"tax document", models.DocumentTypeTaxDocument, true, nil, []documents.Field{issue, tax, paid}},
		{"estimate", models.DocumentTypeInvoice, true, &documents.PageEstimate{ExpiresOn: day("2026-10-30")}, []documents.Field{issue, expiry}},
	} {
		inv := models.Invoice{
			Language: models.LanguageEnglish, DocumentType: tc.kind,
			IssuedOn: day("2026-10-02"), TaxableFulfillmentDue: new(day("2026-10-01")),
			PaidOn: new(day("2026-10-04")), DueOn: day("2026-10-16"),
		}
		inv.Supplier.V.VatPayer = tc.payer
		p := printedPage(t, documents.PageInput{Invoice: inv, Estimate: tc.estimate})
		if !slices.Equal(p.Dates, tc.dates) {
			t.Errorf("%s dates %v, want %v", tc.name, p.Dates, tc.dates)
		}
		if tc.estimate == nil && (p.Raw.TaxableOn == tax.Value) != slices.Contains(tc.dates, tax) {
			t.Errorf("%s taxable date %q", tc.name, p.Raw.TaxableOn)
		}
	}
}

func TestPrintedTotals(t *testing.T) {
	t.Parallel()
	inv := models.Invoice{
		Currency: "EUR", Language: models.LanguageEnglish, DocumentType: models.DocumentTypeInvoice,
		ExchangeRate: numeric.FromInt(25), Total: numeric.FromInt(121), TotalLocal: numeric.FromInt(3025),
	}
	inv.Supplier.V.VatPayer = true
	inv.VatRows.V = []models.VatRow{{Rate: numeric.FromInt(21), Base: numeric.FromInt(100), Vat: numeric.FromInt(21), BaseLocal: numeric.FromInt(2500), VatLocal: numeric.FromInt(525)}}
	input := documents.PageInput{Invoice: inv, LocalCurrency: "CZK", Appearance: models.DefaultAppearance(1)}
	p := printedPage(t, input)
	if p.VatTable == nil || !p.VatTable.LocalColumns || len(p.VatTable.Rows) != 1 || p.VatTable.Rows[0].VatLocal != "CZK\u00a0525.00" || !strings.Contains(p.LocalTotal, "CZK\u00a03,025.00") {
		t.Errorf("foreign totals %q rounding %q VAT %+v", p.LocalTotal, p.Rounding, p.VatTable)
	}
	input.Appearance.DomesticTotals = false
	input.Invoice.DocumentType = models.DocumentTypeProforma

	p = printedPage(t, input)
	if p.VatTable == nil || p.VatTable.LocalColumns || p.LocalTotal != "" || p.Rounding != "" {
		t.Errorf("proforma total %q rounding %q VAT %+v", p.LocalTotal, p.Rounding, p.VatTable)
	}
	input.Invoice.VatRows.V = nil
	if printedPage(t, input).VatTable != nil {
		t.Error("empty VAT breakdown displayed")
	}
	cash := models.Invoice{Language: models.LanguageEnglish, DocumentType: models.DocumentTypeInvoice, PaymentMethod: models.PaymentMethodCash, Currency: "CZK", Total: numeric.FromInt(100), Rounding: numeric.MustParse("0.25")}
	p = printedPage(t, documents.PageInput{Invoice: cash, LocalCurrency: "CZK"})
	if p.Rounding != "CZK\u00a00.25" || p.RoundingLabel != "Rounding" {
		t.Errorf("cash rounding %q %q", p.RoundingLabel, p.Rounding)
	}
}

func TestPrintedAdvanceBreakdown(t *testing.T) {
	t.Parallel()
	row := models.AdvanceVatRow{Rate: numeric.FromInt(21), Base: numeric.FromInt(100), Vat: numeric.FromInt(21)}
	inv := models.Invoice{Language: models.LanguageEnglish, Currency: "EUR", Total: numeric.FromInt(242), Payable: numeric.FromInt(121)}
	inv.Advances.V = []models.InvoiceAdvance{{Number: new("A-1"), Total: numeric.FromInt(121), VatRows: []models.AdvanceVatRow{row}}}
	inv.Supplier.V.VatPayer = true
	inv.VatRowsAfterAdvances = &db.JSON[[]models.AdvanceVatRow]{V: []models.AdvanceVatRow{row}}
	input := documents.PageInput{Invoice: inv, LocalCurrency: "EUR"}
	p := printedPage(t, input)
	if p.Advances == nil || len(p.Advances.VatRows) != 1 || p.Advances.VatRows[0].Vat != "€21.00" || p.Total != "€121.00" {
		t.Errorf("total %q, advances %+v", p.Total, p.Advances)
	}
	input.Invoice.VatRowsAfterAdvances = nil
	input.Invoice.Advances.V[0].VatRows = nil
	if a := printedPage(t, input).Advances; a == nil || a.ShowVat || len(a.VatRows) != 0 {
		t.Errorf("untaxed advance %+v", a)
	}
}

func TestPrintedLineDetail(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		quantity int64
		unit     string
		detailed bool
	}{{1, "", false}, {2, "", true}, {1, "h", true}} {
		inv := models.Invoice{Currency: "EUR", Language: models.LanguageEnglish}
		inv.Lines.V = []models.DocumentLine{{Name: "Hosting\nOctober", Quantity: numeric.FromInt(tc.quantity), UnitName: tc.unit, UnitPrice: numeric.FromInt(50)}}
		lines := printedPage(t, documents.PageInput{Invoice: inv}).Lines
		if lines.Detailed != tc.detailed || len(lines.Rows) != 1 || !slices.Equal(lines.Rows[0].Name, []string{"Hosting", "October"}) || lines.Rows[0].UnitPrice != "€50.00" {
			t.Errorf("%d %q lines %+v", tc.quantity, tc.unit, lines)
		}
	}
}

func TestPrintedSupplierAndAppearance(t *testing.T) {
	t.Parallel()
	inv := models.Invoice{Language: models.LanguageEnglish, Theme: models.ThemeFlare}
	inv.Supplier.V = models.PartySnapshot{Street: new("Main St"), Zip: new("11000"), City: new("Praha"), VatMode: models.VatModeIdentifiedPerson, VatNo: new("CZ12345679")}
	input := documents.PageInput{Invoice: inv, Appearance: models.Appearance{ThemeColor: "#ffffff"}}
	p := printedPage(t, input)
	if !slices.Equal(p.Supplier.Address, []string{"Main St", "11000 Praha"}) || !slices.Equal(p.Supplier.IDs, []documents.Field{{Label: "VAT ID", Value: "CZ12345679"}}) {
		t.Errorf("supplier %+v", p.Supplier)
	}
	if p.OnColor != "#1f1f1f" || p.Lang != "en" || p.Theme != models.ThemeFlare {
		t.Errorf("foreground %q language %q theme %q", p.OnColor, p.Lang, p.Theme)
	}
	input.Invoice.Theme = ""
	if theme := printedPage(t, input).Theme; theme != models.ThemeFolio {
		t.Errorf("default theme %q", theme)
	}
}

func TestPrintedCustomMethodAndCorrectionReason(t *testing.T) {
	t.Parallel()
	inv := models.Invoice{Language: models.LanguageEnglish, DocumentType: models.DocumentTypeCorrection, PaymentMethod: models.PaymentMethodCustom, CustomPaymentMethod: new("Store credit"), PaymentReference: new("415"), Note: new("Wrong size\nReturned"), Currency: "EUR", Total: numeric.FromInt(-10)}
	input := documents.PageInput{Invoice: inv, LocalCurrency: "EUR"}
	p := printedPage(t, input)
	want := []documents.Field{{Label: "Payment reference", Value: "415"}, {Label: "Payment method", Value: "Store credit"}}
	if !slices.Equal(p.Payment, want) || p.Raw.PaymentMethod != "Store credit" {
		t.Errorf("payment fields %v, method %q", p.Payment, p.Raw.PaymentMethod)
	}
	if p.Note == nil || p.Note.Label != "Reason for correction" || !slices.Equal(p.Note.Lines, []string{"Wrong size", "Returned"}) {
		t.Errorf("correction note %+v", p.Note)
	}
	if p.Advances != nil || p.Total != "-€10.00" {
		t.Errorf("unexpected settlement %v, total %q", p.Advances, p.Total)
	}
	original, _ := date.Parse("2026-11-18")
	input.Invoice.Supplier.V.Country = new("DE")
	input.Corrects = &documents.Corrected{Number: new("ORIGINAL"), IssuedOn: original}
	p = printedPage(t, input)
	wantReference := documents.Field{Label: "Invoice", Value: "ORIGINAL (" + documents.FormatDate(original, inv.Language) + ")"}
	if !slices.Contains(p.Payment, wantReference) {
		t.Fatalf("missing original invoice reference: %v", p.Payment)
	}
	input.Invoice.DocumentType = models.DocumentTypeInvoice
	input.Estimate = &documents.PageEstimate{}
	p = printedPage(t, input)
	if len(p.Payment) != 0 || p.Note == nil || p.Note.Label != "" {
		t.Errorf("estimate payment %v, note %+v", p.Payment, p.Note)
	}
}

func TestPrintedExchangeRateLocale(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		language models.Language
		rate     string
	}{{models.LanguageEnglish, "24.615"}, {models.LanguageCzech, "24,615"}} {
		inv := models.Invoice{Language: tc.language, Currency: "EUR", ExchangeRate: numeric.MustParse("24.615000")}
		p := printedPage(t, documents.PageInput{Invoice: inv, LocalCurrency: "CZK", Appearance: models.Appearance{DomesticTotals: true}})
		if !strings.Contains(p.LocalTotal, tc.rate+" / 1 EUR") {
			t.Errorf("expected %s in %q", tc.rate, p.LocalTotal)
		}
	}
}

func TestPrintDefaultsWithoutLanguageOrSupplierVatNumber(t *testing.T) {
	t.Parallel()
	input := documents.PageInput{}
	input.Invoice.Supplier.V.VatMode = models.VatModeIdentifiedPerson
	p := printedPage(t, input)
	if p.Lang != "en" || !slices.Equal(p.Supplier.IDs, []documents.Field{{Value: "Not a VAT payer"}}) {
		t.Errorf("language %q, supplier %v", p.Lang, p.Supplier.IDs)
	}
	for _, weight := range []string{"400", "700"} {
		if strings.Count(string(p.FontFace), "font-weight:"+weight+";src:url(data:font/woff2;base64,") != 2 {
			t.Errorf("missing embedded Latin or extended Latin font for %s", weight)
		}
	}
}

func TestPrintedQuoteUsesItsExpiryAndFullPrice(t *testing.T) {
	t.Parallel()
	inv := models.Invoice{Language: models.LanguageEnglish, Currency: "EUR", Total: numeric.FromInt(125), DueOn: date.Date{Year: 2026, Month: 12, Day: 29}}
	estimate := &documents.PageEstimate{Quote: true, ExpiresOn: date.Date{Year: 2027, Month: 1, Day: 8}}
	p := printedPage(t, documents.PageInput{Invoice: inv, LocalCurrency: "EUR", Estimate: estimate})
	if p.Title != "Quote" || p.Raw.DueOn != "08/01/2027" || p.AmountDue != "€125.00" {
		t.Fatalf("quote %q expires %q with total %q", p.Title, p.Raw.DueOn, p.AmountDue)
	}
}

func TestPrintedReverseChargeExplainsWhoAccountsForVAT(t *testing.T) {
	t.Parallel()
	inv := models.Invoice{Language: models.LanguageEnglish, Currency: "EUR", TransferredTaxLiability: true}
	inv.Supplier.V.VatPayer = true
	p := printedPage(t, documents.PageInput{Invoice: inv, LocalCurrency: "EUR"})
	if p.ReverseCharge != "Reverse charge: the customer is liable to account for the VAT." {
		t.Fatalf("reverse charge notice %q", p.ReverseCharge)
	}
}

func TestPrintedExemptionFollowsTheClassifiedLineAndTaxPoint(t *testing.T) {
	t.Parallel()
	inv := models.Invoice{Language: models.LanguageEnglish, Currency: "EUR", IssuedOn: date.Date{Year: 2021, Month: 1, Day: 2}}
	inv.Supplier.V.Country, inv.Supplier.V.VatPayer = new("CZ"), true
	inv.Client.V.Country, inv.Client.V.VatNo = new("GB"), new("GB123456789")
	inv.Lines.V = []models.DocumentLine{{VatTreatment: models.VatIntraCommunity}}
	page := func() string {
		return printedPage(t, documents.PageInput{Invoice: inv, LocalCurrency: "CZK"}).ReverseCharge
	}
	if got := page(); got != "" {
		t.Fatalf("after transition: %q", got)
	}
	inv.TaxableFulfillmentDue = &date.Date{Year: 2020, Month: 12, Day: 31}
	if got := page(); got != "Exempt intra-Community supply of goods (Article 138 of Directive 2006/112/EC)." {
		t.Fatalf("before transition: %q", got)
	}
}

func TestPrintedGermanSmallBusinessStatesTheTaxNumberAndTheExemption(t *testing.T) {
	t.Parallel()
	for lang, want := range map[models.Language][]documents.Field{
		models.LanguageGerman:  {{Value: "Steuerfrei als Kleinunternehmer gemäß § 19 UStG."}, {Label: "Steuernummer", Value: "21/815/08150"}},
		models.LanguageEnglish: {{Value: "VAT exempt under the small business scheme (§ 19 UStG)."}, {Label: "Tax number (Steuernummer)", Value: "21/815/08150"}},
		models.LanguageCzech:   {{Value: "Osvobozeno od DPH jako malý podnikatel podle § 19 UStG."}, {Label: "Steuernummer", Value: "21/815/08150"}},
		models.LanguageSlovak:  {{Value: "Oslobodené od DPH ako malý podnikateľ podľa § 19 UStG."}, {Label: "Steuernummer", Value: "21/815/08150"}},
	} {
		inv := models.Invoice{Language: lang}
		inv.Supplier.V = models.PartySnapshot{Country: new("DE"), Identities: models.Identities{{Type: "de-tax-number", Code: "21/815/08150"}}, VatMode: models.VatModeNonPayer, SmallBusiness: true}
		if ids := printedPage(t, documents.PageInput{Invoice: inv}).Supplier.IDs; !slices.Equal(ids, want) {
			t.Errorf("%s: supplier %v", lang, ids)
		}
	}
	elsewhere := models.Invoice{Language: models.LanguageGerman}
	elsewhere.Supplier.V = models.PartySnapshot{Country: new("AT"), VatMode: models.VatModeNonPayer, SmallBusiness: true}
	if ids := printedPage(t, documents.PageInput{Invoice: elsewhere}).Supplier.IDs; !slices.Equal(ids, []documents.Field{{Value: "Steuerfrei als Kleinunternehmer."}}) {
		t.Errorf("a small business outside Germany cites the German statute: %v", ids)
	}
	issuedBefore := models.Invoice{Language: models.LanguageGerman}
	issuedBefore.Supplier.V = models.PartySnapshot{Country: new("DE"), VatMode: models.VatModeNonPayer}
	if ids := printedPage(t, documents.PageInput{Invoice: issuedBefore}).Supplier.IDs; !slices.Equal(ids, []documents.Field{{Value: "Nicht umsatzsteuerpflichtig"}}) {
		t.Errorf("an invoice issued without the exemption %v", ids)
	}
}
