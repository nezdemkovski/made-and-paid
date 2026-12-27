package cz

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/num"

	"app/support/tax/countries/cz/incometax"
	"app/support/tax/country"
	"app/support/tax/decimal"
)

func row(rate int64, base, vat string) country.VATRow {
	return country.VATRow{
		Rate: num.MakePercentage(rate, 2), Base: decimal.NewMoney(decimal.MustParse(base)), VAT: decimal.NewMoney(decimal.MustParse(vat)),
	}
}

func period(withEU bool) []country.VATDocument {
	docs := []country.VATDocument{
		{Kind: country.Issued, ID: 1, Number: "1", Date: "2026-11-01", PartyVatNo: "CZ12345679",
			Rows: []country.VATRow{row(21, "1000.50", "210.11"), row(0, "7", "0")}},
		{Kind: country.Received, ID: 2, Number: "FV", Date: "2026-11-02", PartyVatNo: "CZ87654321",
			Rows: []country.VATRow{row(21, "20000", "4200")}},
		{Kind: country.Received, ID: 4, Number: "4", Date: "2026-11-03", PartyVatNo: "IE6388047V", PartyCountry: "IE",
			ReverseCharge: true, Rows: []country.VATRow{row(21, "100", "21")}},
	}
	if withEU {
		docs = append(docs, country.VATDocument{Kind: country.Issued, ID: 3, Number: "3", Date: "2026-11-03", PartyVatNo: "DE123",
			PartyCountry: "DE", ReverseCharge: true, ReverseChargeCode: "3", Rows: []country.VATRow{row(21, "500.5", "0")}})
	}
	return docs
}

func TestSummaryOfTheVATFilings(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		docs []country.VATDocument
		want string
	}{
		{name: "an excess deduction with an EU service", docs: period(true), want: "231.00 4221.00 -3990.00 [vat-return control-statement recapitulative-statement]"},
		{name: "no EU services: no recapitulative statement", docs: period(false), want: "231.00 4221.00 -3990.00 [vat-return control-statement]"},
		{name: "VAT to pay", docs: period(false)[:1], want: "210.00 0.00 210.00 [vat-return control-statement]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := Czechia{}.SummarizeVATFilings(country.VATFilingsInput{Documents: tc.docs})
			if got := fmt.Sprintf("%s %s %s %v", s.OutputVAT.Round(), s.Deduction.Round(), s.Result.Round(), s.Forms); got != tc.want {
				t.Errorf("summary %s, want %s", got, tc.want)
			}
		})
	}
}

func TestVATSummaryAddsOnlyRoundedReturnLines(t *testing.T) {
	t.Parallel()
	docs := []country.VATDocument{
		{Kind: country.Issued, Date: "2026-11-01", Rows: []country.VATRow{row(21, "50", "10.50"), row(12, "87.50", "10.50")}},
		{Kind: country.Received, Date: "2026-11-02", PartyVatNo: "CZ87654321", Rows: []country.VATRow{row(21, "59.48", "12.49"), row(12, "104.08", "12.49")}},
		{Kind: country.Issued, Date: "2026-11-03", PartyCountry: "DE", PartyVatNo: "DE123", ReverseCharge: true, ReverseChargeCode: "0", Rows: []country.VATRow{row(0, "20.50", "0")}},
		{Kind: country.Issued, Date: "2026-11-04", PartyCountry: "DE", PartyVatNo: "DE123", ReverseCharge: true, ReverseChargeCode: "3", Rows: []country.VATRow{row(0, "30.50", "0")}},
	}
	s := Czechia{}.SummarizeVATFilings(country.VATFilingsInput{Documents: docs})
	if got := fmt.Sprintf("%s %s %s %s %s %s", s.OutputVAT.Round(), s.Deduction.Round(), s.Result.Round(), s.OwnTax.Round(), s.ExcessDeduction.Round(), s.EUServices.Round()); got != "22.00 24.00 -2.00 0.00 2.00 52.00" {
		t.Fatalf("summary %s", got)
	}
}

func TestWritesAVATFilingForm(t *testing.T) {
	t.Parallel()
	filer := country.Filer{LegalPerson: true, Name: "X s.r.o.", VatNo: "CZ87654321", TaxOffice: "451", ReverseChargeCode: "4"}
	for _, tc := range []struct {
		name  string
		form  country.Form
		filer country.Filer
		want  string
		err   error
		loc   string
	}{
		{name: "the control statement", form: country.FormControlStatement, filer: filer, want: "<DPHKH1>"},
		{name: "a legal person files under its name", form: country.FormReturn, filer: filer, want: `zkrobchjm="X s.r.o."`},
		{name: "a natural person files under the full name", form: country.FormReturn,
			filer: country.Filer{Name: "Jana", FullName: "Jana Marie Nováková", VatNo: "CZ8001011234", TaxOffice: "451"}, want: `jmeno="Jana Marie" prijmeni="Nováková"`},
		{name: "an unknown form", form: "XXX", filer: filer, err: country.ErrUnknownForm},
		{name: "a filer without a tax office", form: country.FormControlStatement, filer: country.Filer{Name: "X", VatNo: "CZ87654321"}, loc: "filer.taxOffice"},
		{name: "a missing VAT number", form: country.FormReturn, filer: country.Filer{TaxOffice: "451"}, loc: "filer.vatNo"},
		{name: "an invalid VAT number", form: country.FormRecapitulative, filer: country.Filer{TaxOffice: "451", VatNo: "CZ12A"}, loc: "filer.vatNo"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f, err := Czechia{}.WriteVATFiling(country.VATFormOptions{
				VATFilingsInput: country.VATFilingsInput{Documents: period(true)},
				Form:            tc.form, Period: country.Period{Year: 2026, Month: 11}, FiledOn: "2026-12-20", Filer: tc.filer,
			})
			var input *country.InputError
			switch {
			case tc.err != nil:
				if !errors.Is(err, tc.err) {
					t.Fatalf("err %v, want %v", err, tc.err)
				}
			case tc.loc != "":
				if !errors.As(err, &input) || input.Location != tc.loc {
					t.Fatalf("err %v, want an input error at %s", err, tc.loc)
				}
			default:
				if err != nil || f.ContentType != xmlContentType || !strings.Contains(string(f.Data), tc.want) {
					t.Fatalf("file %s %.200s %v", f.ContentType, f.Data, err)
				}
			}
		})
	}
}

func TestEstimateReadsTheSettings(t *testing.T) {
	t.Parallel()
	flatRate := 60
	for _, tc := range []struct {
		name     string
		settings IncomeTaxSettings
		want     string
		loc      string
	}{
		{name: "flat rate expenses", settings: IncomeTaxSettings{AccountingType: incometax.FlatRate, FlatRate: &flatRate, ApplyBasicDiscount: true},
			want: "600000.00 400000.00 {SideActivity:false AppliedFlatRate:60}"},
		{name: "the default flat rate", settings: IncomeTaxSettings{AccountingType: incometax.FlatRate},
			want: "600000.00 400000.00 {SideActivity:false AppliedFlatRate:60}"},
		{name: "an unknown accounting type", settings: IncomeTaxSettings{AccountingType: "cash"}, loc: "settings.accountingType"},
		{name: "no accounting type", loc: "settings.accountingType"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			e, err := estimateIncomeTax(country.IncomeTaxInput[IncomeTaxSettings]{
				Year: 2026, Months: 12, Income: []decimal.Money{decimal.NewMoney(decimal.MustParse("1000000"))}, Settings: tc.settings,
			})
			if tc.loc != "" {
				var input *country.InputError
				if !errors.As(err, &input) || input.Location != tc.loc {
					t.Fatalf("err %v, want an input error at %s", err, tc.loc)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := fmt.Sprintf("%s %s %+v", e.Expenses.Round(), e.Profit.Round(), e.Details); got != tc.want {
				t.Fatalf("estimate %s, want %s", got, tc.want)
			}
		})
	}
}

func TestTaxYearDetails(t *testing.T) {
	t.Parallel()
	y := incomeTaxYear(2026)
	d := y.Details
	if fmt.Sprint(y.Years) != "[2025 2026 2027]" || fmt.Sprint(y.AdvanceMonths) != "[3 6 9 12]" ||
		d.BasicDiscount.Round().String() != "30840.00" || d.Minimums.ReducedSocialBase == nil {
		t.Fatalf("year %v %v %+v", y.Years, y.AdvanceMonths, d)
	}
}

func TestUnitKey(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		want cbc.Key
	}{
		{name: "ks", want: "piece"},
		{name: " Ks. ", want: "piece"},
		{name: "HOD.", want: "h"},
		{name: "m²", want: "m2"},
		{name: "dní", want: "day"},
		{name: "kWh", want: "kwh"},
		{name: "balík"},
		{name: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if k, ok := (Czechia{}).UnitKey(tc.name); k != tc.want || ok != (tc.want != "") {
				t.Fatalf("unit %q %v", k, ok)
			}
		})
	}
}

func TestUnitName(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		key  cbc.Key
		want string
	}{
		{key: "piece", want: "ks"},
		{key: "h", want: "hod"},
		{key: "mon", want: "měs"},
		{key: "kg"},
	} {
		t.Run(tc.key.String(), func(t *testing.T) {
			t.Parallel()
			if n, ok := (Czechia{}).UnitName(tc.key); n != tc.want || ok != (tc.want != "") {
				t.Fatalf("name %q %v", n, ok)
			}
		})
	}
}

func TestAnIdentifiedPersonsSelfAssessedVatIsOutputTaxWithoutDeduction(t *testing.T) {
	t.Parallel()
	december := []country.VATDocument{
		{Kind: country.Issued, ID: 1, Number: "2026-0008", Date: "2026-12-02", PartyName: "Zákazník a.s.", PartyVatNo: "CZ12345678",
			PartyCountry: "CZ", Rows: []country.VATRow{row(21, "10000", "2100")}},
		{Kind: country.Received, ID: 2, Number: "N20261212", Date: "2026-12-03", PartyName: "Parita Software GmbH", PartyVatNo: "DE123456789",
			PartyCountry: "DE", ReverseCharge: true, Rows: []country.VATRow{row(21, "1000", "210")}},
	}
	for _, tc := range []struct {
		name             string
		identifiedPerson bool
		want             string
	}{
		{name: "a VAT payer deducts it", want: "2310.00 210.00 2100.00"},
		{name: "an identified person does not", identifiedPerson: true, want: "2310.00 0.00 2310.00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := Czechia{}.SummarizeVATFilings(country.VATFilingsInput{Documents: december, IdentifiedPerson: tc.identifiedPerson})
			if got := fmt.Sprintf("%s %s %s", s.OutputVAT.Round(), s.Deduction.Round(), s.Result.Round()); got != tc.want {
				t.Errorf("summary %s, want %s", got, tc.want)
			}
		})
	}
}

func TestUnsupportedIncomeTaxYearsReturnAnInputError(t *testing.T) {
	t.Parallel()
	for _, year := range []int{2024, 2028} {
		_, err := estimateIncomeTax(country.IncomeTaxInput[IncomeTaxSettings]{Year: year, Months: 12, Settings: IncomeTaxSettings{AccountingType: incometax.FlatRate}})
		var input *country.InputError
		if !errors.As(err, &input) || input.Location != "year" {
			t.Errorf("year %d: %v", year, err)
		}
	}
}

func TestCompanyProfile(t *testing.T) {
	t.Parallel()
	r := country.NewRegistry()
	Register(r)
	p := r.Profile("CZ")
	want := country.Capabilities{
		AccountingReports: []country.AccountingReport{},
		Fiscalization:     FiscalizationEET, VATFilings: true, IncomeTax: true, VATThreshold: true,
		DailyExchangeRates: true, ExchangeRateSource: "ČNB", AutomaticPaymentReference: true, DomesticBankLookup: true, PaymentQRCode: true,
		CrossBorderGoods: true, VATReportingFields: true, RegistrationGuidance: true, CompanyRegistry: true,
		PaymentAdjustment: &country.PaymentAdjustment{Currency: "CZK", Limit: "1.99"},
		InvoiceFormats:    []country.FormatKey{FormatISDOC}, ReadableFormat: FormatISDOC, ExpenseFormat: FormatISDOC,
	}
	if !reflect.DeepEqual(p.Capabilities, want) {
		t.Errorf("got %+v, want %+v", p.Capabilities, want)
	}
	if !p.IdentifiedPerson {
		t.Error("missing identified person VAT status")
	}
	if p.Defaults.DocumentLanguage != "cs" || p.Defaults.CashRegisterName != "Pokladna" {
		t.Errorf("unexpected defaults %+v", p.Defaults)
	}
	if f, ok := r.Format(p.Capabilities.ReadableFormat); !ok || f.Write == nil || f.Read == nil {
		t.Error("the advertised format cannot be written and read back")
	}
}

func TestOnlyEUSalesOfGoodsAndTriangulationLeaveTheReverseChargeNote(t *testing.T) {
	sale := func(partyCountry, code, date string) country.VATDocument {
		return country.VATDocument{Kind: country.Issued, Date: date, PartyCountry: partyCountry, ReverseCharge: true, ReverseChargeCode: code}
	}
	domestic := sale("DE", "0", "2026-11-03")
	domestic.DomesticRC = true
	northern := sale("GB", "0", "2026-11-03")
	northern.PartyVatNo = "XI123456789"
	explicit := sale("DE", "", "2026-11-03")
	explicit.ReverseCharge, explicit.ZeroTreatment = false, country.VATIntraCommunity
	received := sale("DE", "0", "2026-11-03")
	received.Kind = country.Received
	for name, tc := range map[string]struct {
		doc  country.VATDocument
		want country.SupplyNote
	}{
		"domestic supply to an EU buyer": {domestic, country.SupplyNoteReverseCharge},
		"Northern Irish goods":           {northern, country.SupplyNoteExemptEUGoods},
		"missing EU registration":        {explicit, country.SupplyNoteNone},
		"EU goods":                       {sale("DE", "0", "2026-11-03"), country.SupplyNoteExemptEUGoods},
		"EU transfer of own goods":       {sale("de", "1", "2026-11-03"), country.SupplyNoteExemptEUGoods},
		"EU triangulation":               {sale("SK", "2", "2026-11-03"), country.SupplyNoteTriangulation},
		"EU services":                    {sale("DE", "3", "2026-11-03"), country.SupplyNoteReverseCharge},
		"EU sale without a supply code":  {sale("DE", "", "2026-11-03"), country.SupplyNoteReverseCharge},
		"domestic reverse charge":        {sale("CZ", "0", "2026-11-03"), country.SupplyNoteReverseCharge},
		"goods to a non-EU country":      {sale("US", "0", "2026-11-03"), country.SupplyNoteReverseCharge},
		"goods to the UK after it left":  {sale("GB", "0", "2026-11-03"), country.SupplyNoteReverseCharge},
		"received EU goods":              {received, country.SupplyNoteReverseCharge},
	} {
		if got := (Czechia{}).IssuedSupplyNote(tc.doc); got != tc.want {
			t.Errorf("%s: note = %q, want %q", name, got, tc.want)
		}
	}
}
