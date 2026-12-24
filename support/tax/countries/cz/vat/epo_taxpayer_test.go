package vat

import (
	"strings"
	"testing"
)

func TestSplitStreet(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ street, name, number, orientation string }{
		{"Dlouhá 12/3", "Dlouhá", "12", "3"},
		{"Náměstí", "Náměstí", "", ""},
	} {
		t.Run(tc.street, func(t *testing.T) {
			t.Parallel()
			if n, p, o := splitStreet(tc.street); n != tc.name || p != tc.number || o != tc.orientation {
				t.Fatalf("street %s %s %s", n, p, o)
			}
		})
	}
}

func TestFilingContactFieldsFollowTheForm(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		form             Form
		phone, wantPhone string
		wantEmail        bool
	}{
		{FormReturn, "+420 777 123 456", "+420777123456", true},
		{FormReturn, "+420 123 456 789 012", "", true},
		{FormReturn, "123456789", "123456789", true},
		{FormControlStatement, "+420 777 123 456", "+420777123456", true},
		{FormRecapitulative, "123456789", "", false},
	} {
		t.Run(string(tc.form)+"/"+tc.phone, func(t *testing.T) {
			t.Parallel()
			taxpayer := testTaxpayer
			taxpayer.Phone = tc.phone
			x := string(mustEPO(t, EPOOptions{Form: tc.form, Taxpayer: taxpayer, Documents: periodDocuments(), Period: Period{Year: 2026, Month: 11}, FiledOn: "2026-12-12"}))
			if strings.Contains(x, " c_telef=") != (tc.wantPhone != "") || tc.wantPhone != "" && !strings.Contains(x, `c_telef="`+tc.wantPhone+`"`) || strings.Contains(x, " email=") != tc.wantEmail {
				t.Errorf("unexpected contact fields in %s", x)
			}
		})
	}
}

func TestFilingPhoneAtLengthLimit(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ phone, want string }{
		{"+420 777123456", "+420 777123456"},
		{"+421 123 456 7890", "+4211234567890"},
	} {
		tax := testTaxpayer
		tax.Phone = tc.phone
		x := string(mustEPO(t, EPOOptions{Form: FormReturn, Taxpayer: tax, Period: Period{Year: 2026, Month: 11}, FiledOn: "2026-12-12"}))
		if !strings.Contains(x, `c_telef="`+tc.want+`"`) {
			t.Errorf("phone %q: %s", tc.phone, x)
		}
	}
}

func TestFilerFieldWidthsApplyToTheEmittedNameAndSplitAddress(t *testing.T) {
	t.Parallel()
	payer := testTaxpayer
	payer.Type = NaturalPerson
	payer.FirstName, payer.LastName = strings.Repeat("Š", 30), strings.Repeat("Ž", 36)
	payer.Street = strings.Repeat("Ř", 38) + " 123456/1234"
	for _, form := range []Form{FormReturn, FormControlStatement, FormRecapitulative} {
		opts := EPOOptions{Form: form, Documents: periodDocuments(), Taxpayer: payer, Period: Period{Year: 2026, Month: 11}}
		x := string(mustEPO(t, opts))
		if !strings.Contains(x, `c_pop="123456" c_orient="1234"`) || !strings.Contains(x, payer.FirstName) {
			t.Fatal(x)
		}
		for _, change := range []func(*Taxpayer){
			func(t *Taxpayer) { t.FirstName += "Š" },
			func(t *Taxpayer) { t.LastName += "Ž" },
			func(t *Taxpayer) { t.Street += "5" },
			func(t *Taxpayer) { t.Street = "X 1234567" },
			func(t *Taxpayer) { t.Street = "X" + t.Street },
		} {
			opts.Taxpayer = payer
			change(&opts.Taxpayer)
			requireFilingRestriction(t, opts, FilerDetails)
		}
	}
}
