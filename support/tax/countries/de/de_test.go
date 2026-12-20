package de_test

import (
	"reflect"
	"testing"

	"github.com/invopop/gobl/org"

	"app/support/tax"
	"app/support/tax/country"
)

func TestGermanyOffersXRechnungZUGFeRDAndATaxNumber(t *testing.T) {
	t.Parallel()
	r := tax.NewRegistry()
	p := r.Profile("DE")
	want := country.Capabilities{
		Fiscalization: country.FiscalizationNone, SmallBusinessExemption: true, BuyerReference: true,
		InvoiceFormats: []country.FormatKey{"xrechnung", "zugferd", "peppol-ubl"}, ReadableFormat: "xrechnung",
	}
	if !reflect.DeepEqual(p.Capabilities, want) || p.Defaults.DocumentLanguage != "de" || p.IdentifiedPerson {
		t.Fatalf("profile %+v", p)
	}
	if got := r.Archives("DE"); !reflect.DeepEqual(got, []string{"xrechnung.zip", "ubl.zip"}) {
		t.Errorf("archives %v", got)
	}
	if f, _ := r.Format("zugferd"); !f.EmbedInPDF || f.FileName("2026-0001") != "2026-0001.pdf" || f.ContentType != "application/pdf" {
		t.Errorf("zugferd %+v", f)
	}
	number, ok := country.TaxScopedType("DE")
	if !ok || number.Key != "de-tax-number" || number.Gobl != (country.GoblIdentity{Key: "de-tax-number", Scope: org.IdentityScopeTax}) {
		t.Errorf("tax number %+v", number)
	}
	if reg, _ := country.RegistrationType("DE"); reg.Key != "registration" {
		t.Errorf("registration %+v", reg)
	}
	cz := r.Profile("CZ").Capabilities
	if cz.SmallBusinessExemption || cz.BuyerReference || cz.ExpenseFormat != "isdoc" {
		t.Errorf("Czechia %+v", cz)
	}
	if _, ok := country.TaxScopedType("CZ"); ok {
		t.Error("Czechia gained a tax-scoped identity")
	}
}
