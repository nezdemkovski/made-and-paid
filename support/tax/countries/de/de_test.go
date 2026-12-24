package de_test

import (
	"reflect"
	"testing"

	"github.com/invopop/gobl/org"
	goblde "github.com/invopop/gobl/regimes/de"

	"app/models"
	"app/support/tax"
	"app/support/tax/countries/cz"
	"app/support/tax/countries/de/xinvoice"
	"app/support/tax/country"
	"app/support/tax/peppol"
)

func TestGermanyOffersXRechnungZUGFeRDAndATaxNumber(t *testing.T) {
	t.Parallel()
	r := tax.NewRegistry()
	p := r.Profile("DE")
	want := country.Capabilities{
		Fiscalization: country.FiscalizationNone, DocumentArchive: true, MonthlyExchangeRates: true, CrossBorderGoods: true, SmallBusinessExemption: true, BuyerReference: true,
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
