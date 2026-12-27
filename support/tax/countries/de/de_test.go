package de_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/org"
	goblde "github.com/invopop/gobl/regimes/de"
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/models"
	"app/support/tax"
	"app/support/tax/countries/cz"
	"app/support/tax/countries/de"
	"app/support/tax/countries/de/xinvoice"
	"app/support/tax/country"
	"app/support/tax/peppol"
)

func TestGermanyOffersXRechnungZUGFeRDAndATaxNumber(t *testing.T) {
	t.Parallel()
	r := tax.NewRegistry()
	p := r.Profile("DE")
	want := country.Capabilities{
		AccountingReports: []country.AccountingReport{country.GermanVATWorksheet, country.DATEV, country.GermanCashLedger},
		Fiscalization:     country.FiscalizationNone, DocumentArchive: true, IBANBankLookup: true, EUPurchaseClassification: true, TurnoverExclusion: true, VATDeduction: true, MonthlyExchangeRates: true, CrossBorderGoods: true, SmallBusinessExemption: true, BuyerReference: true,
		InvoiceFormats: []country.FormatKey{xinvoice.FormatXRechnung, xinvoice.FormatZUGFeRD, peppol.Format.Key}, ReadableFormat: xinvoice.FormatXRechnung,
	}
	if !reflect.DeepEqual(p.Capabilities, want) || p.Defaults.DocumentLanguage != string(models.LanguageGerman) || p.IdentifiedPerson {
		t.Fatalf("profile %+v", p)
	}
	if got := r.Archives("DE"); !reflect.DeepEqual(got, []string{xinvoice.XRechnung.Archive, peppol.Format.Archive}) {
		t.Errorf("archives %v", got)
	}
	if f, _ := r.Format(xinvoice.FormatZUGFeRD); !f.EmbedInPDF || f.FileName("2026-0001") != "2026-0001.pdf" || f.ContentType != "application/pdf" {
		t.Errorf("zugferd %+v", f)
	}
	wantFault := country.Fault{Field: "supplier_tax_number", Code: "SUPPLIER_TAX_NUMBER_REQUIRED", Context: "vat_id", EInvoiceOnly: true}
	germany := de.Germany{}
	if got := germany.MissingTaxNumber(); got != wantFault || germany.Faults()["GOBL-DE-BILL-INVOICE-01"] != got {
		t.Errorf("missing tax number must match the e-invoice validation fault: %+v", got)
	}
	number, ok := country.TaxScopedType("DE")
	if !ok || number.Key != "de-tax-number" || number.Gobl != (country.GoblIdentity{Key: goblde.IdentityKeyTaxNumber, Scope: org.IdentityScopeTax}) {
		t.Errorf("tax number %+v", number)
	}
	if reg, _ := country.RegistrationType("DE"); reg.Key != "registration" {
		t.Errorf("registration %+v", reg)
	}
	czech := r.Profile("CZ").Capabilities
	if czech.SmallBusinessExemption || czech.BuyerReference || czech.ExpenseFormat != cz.FormatISDOC {
		t.Errorf("Czechia %+v", czech)
	}
	if _, ok := country.TaxScopedType("CZ"); ok {
		t.Error("Czechia gained a tax-scoped identity")
	}
}

func TestGermanBankLookupUsesIBANCheckDigitsAndActiveSortCodes(t *testing.T) {
	r := tax.NewRegistry()
	number := "DE89 3704 0044 0532 0130 00"
	bank, ok := r.DomesticBankAccount("DE", number)
	if !ok || bank.Number != number || bank.Name != "Commerzbank" || bank.BIC != "COBADEFFXXX" || bank.IBAN != "DE89370400440532013000" || !bank.Valid {
		t.Fatalf("%+v", bank)
	}
	for _, invalid := range []string{"DE88370400440532013000", "DE36000000000000000000", "37040044"} {
		if _, ok := r.DomesticBankAccount("DE", invalid); ok {
			t.Errorf("suggested bank for %s", invalid)
		}
	}
}

func TestNorthernIrelandGoodsRequireXIAndValidDigitsFrom2021(t *testing.T) {
	start := *cal.NewDate(2021, 1, 1)
	const seller = "DE111111125"
	const buyer = "XI123456782"
	for _, tc := range []struct {
		on            cal.Date
		seller, buyer string
		want          bool
	}{
		{start, seller, buyer, true},
		{*cal.NewDate(2020, 12, 31), seller, buyer, false},
		{start, "", buyer, false},
		{start, seller, "GB123456782", false},
		{start, seller, "XI123456783", false},
	} {
		if got := de.NorthernIrelandGoods(tc.on, tc.seller, tc.buyer); got != tc.want {
			t.Errorf("%+v: got %v", tc, got)
		}
	}
}

func TestGermanEUIdentifiersDistinguishMissingIDsFromDomesticAndNonEUTrade(t *testing.T) {
	on := *cal.NewDate(2026, 1, 1)
	const seller = "DE111111125"
	for _, tc := range []struct {
		seller, country, buyer string
		required, valid        bool
	}{
		{seller, "AT", "ATU12345675", true, true},
		{"", "AT", "ATU12345675", true, false},
		{seller, "AT", "", true, false},
		{seller, "DE", "DE123456788", false, false},
		{seller, "GB", "GB123456782", false, false},
	} {
		if got := de.ReverseChargeIDsRequired(on, tc.country); got != tc.required {
			t.Errorf("%+v: required %v", tc, got)
		}
		if got := de.EUIdentifiers(on, tc.seller, tc.country, tc.buyer); got != tc.valid {
			t.Errorf("%+v: valid %v", tc, got)
		}
	}
}

func TestGermanSupplyNoteDistinguishesMixedGoodsFromSingleExemptions(t *testing.T) {
	germany := de.Germany{}
	for _, tc := range []struct {
		doc  country.VATDocument
		want country.SupplyNote
	}{
		{country.VATDocument{}, country.SupplyNoteNone},
		{country.VATDocument{ReverseCharge: true}, country.SupplyNoteReverseCharge},
		{country.VATDocument{ZeroTreatment: country.VATIntraCommunity}, country.SupplyNoteExemptEUGoods},
		{country.VATDocument{ZeroTreatment: country.VATExport}, country.SupplyNoteExemptExportGoods},
		{country.VATDocument{MixedZeroTreatment: true, ZeroTreatment: country.VATExport}, country.SupplyNoteExemptMixedGoods},
	} {
		tc.doc.Kind = country.Issued
		if got := germany.IssuedSupplyNote(tc.doc); got != tc.want {
			t.Errorf("%+v: got %v, want %v", tc.doc, got, tc.want)
		}
	}
}

func TestGermanWeekendPaymentUsesFridayECBQuoteAndRejectsFutureDates(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{Env: config.NewEnv(map[string]string{"APP_ENV": "testing"})})
	client.TravelTo(time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC))
	httpclienttest.New(client).Respond("www.ecb.europa.eu/stats/eurofxref/eurofxref-hist-90d.xml", httpclienttest.Text(`<Cube xmlns="http://www.ecb.int/vocabulary/2002-08-01/eurofxref" time="2026-12-11"><Cube currency="USD" rate="1.25"/></Cube>`))
	ctx := client.Context()
	today := models.Today(ctx)
	germany := de.Germany{}
	got, err := germany.PaymentRateOn(ctx, "USD", today)
	if err != nil || got.Provider != "ECB" || got.PublishedOn.String() != "2026-12-11" || got.UnitsPerEuro.String() != "1.25" {
		t.Fatalf("weekend payment: %+v, %v", got, err)
	}
	got, err = germany.PaymentRateOn(ctx, "USD", today.AddDays(1))
	if err != country.ErrNoExchangeRate || !reflect.DeepEqual(got, country.PaymentRate{}) {
		t.Fatalf("future payment: %+v, %v", got, err)
	}
}
