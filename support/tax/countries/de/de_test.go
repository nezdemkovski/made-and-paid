package de_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/invopop/gobl/org"
	goblde "github.com/invopop/gobl/regimes/de"
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/date"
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
		Fiscalization:     country.FiscalizationNone, DocumentArchive: true, IBANBankLookup: true, EUPurchaseClassification: true, TurnoverExclusion: true, VATDeduction: true, MonthlyExchangeRates: true, ExchangeRateSource: "Deutsche Bundesbank", CrossBorderGoods: true, SmallBusinessExemption: true, BuyerReference: true,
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
	today := date.Date{Year: 2026, Month: 12, Day: 7}
	number := "DE89 3704 0044 0532 0130 00"
	bank, ok := r.DomesticBankAccount("DE", number, today)
	if !ok || bank.Number != number || bank.Name != "Commerzbank" || bank.BIC != "COBADEFFXXX" || bank.IBAN != "DE89370400440532013000" || !bank.Valid {
		t.Fatalf("%+v", bank)
	}
	for _, invalid := range []string{"DE88370400440532013000", "DE36000000000000000000", "37040044"} {
		if _, ok := r.DomesticBankAccount("DE", invalid, today); ok {
			t.Errorf("suggested bank for %s", invalid)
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
