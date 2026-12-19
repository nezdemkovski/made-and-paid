package country

import (
	"fmt"
	"testing"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
)

type plain struct{ code string }

func (p plain) Code() string   { return p.code }
func (plain) Profile() Profile { return Profile{} }

type formatted struct {
	plain
	formats []string
}

func (formatted) Profile() Profile {
	return Profile{
		Capabilities: Capabilities{LocalInvoiceFormat: "alpha", DomesticBankLookup: true},
		Defaults:     Defaults{DocumentLanguage: "de"},
	}
}

func (f formatted) Formats() map[FormatKey]FormatWriter {
	out := map[FormatKey]FormatWriter{}
	for _, k := range f.formats {
		out[FormatKey(k)] = func(*bill.Invoice, FormatOptions) (File, error) {
			return File{ContentType: "text/plain", Data: []byte(k)}, nil
		}
	}
	return out
}

func (formatted) UnitKey(name string) (cbc.Key, bool) {
	if name != "pc" {
		return "", false
	}
	return "piece", true
}
func (formatted) UnitName(cbc.Key) (string, bool) { return "", false }

func (formatted) RegistrationIdentity() cbc.Code { return "REG" }

func (formatted) PaymentCodes() []PaymentCodeWriter {
	return []PaymentCodeWriter{{Format: "local", Encode: func(p PaymentCode) (string, bool) {
		return "PAY:" + p.Reference, p.Reference != ""
	}}}
}

func registry() *Registry {
	r := NewRegistry()
	r.Register(formatted{plain: plain{"XA"}, formats: []string{"zeta", "alpha"}})
	r.Register(plain{"XB"})
	return r
}

func TestProfileFollowsTheRegisteredModule(t *testing.T) {
	t.Parallel()
	r := registry()
	base := Profile{
		Capabilities: Capabilities{Fiscalization: FiscalizationNone},
		Defaults:     Defaults{DocumentLanguage: "en", CashRegisterName: "Cash register"},
	}
	for _, code := range []string{"XB", "XC", ""} {
		if got := r.Profile(code); got != base {
			t.Errorf("%s: got %+v, want %+v", code, got, base)
		}
	}
	want := base
	want.Capabilities.LocalInvoiceFormat = "alpha"
	want.Capabilities.DomesticBankLookup = true
	want.Defaults.DocumentLanguage = "de"
	if got := r.Profile("xa"); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestFindsACountryInAnyCase(t *testing.T) {
	t.Parallel()
	r := registry()
	for _, tc := range []struct {
		name, code string
		found      bool
	}{
		{name: "upper case", code: "XA", found: true},
		{name: "lower case", code: "xa", found: true},
		{name: "a country without a module", code: "XC"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, ok := r.Get(tc.code); ok != tc.found {
				t.Fatalf("found %v", ok)
			}
		})
	}
}

func TestCodesListsTheRegisteredCountriesSorted(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	r.Register(plain{"xb"})
	r.Register(plain{"XA"})
	if got := r.Codes(); fmt.Sprint(got) != "[XA XB]" {
		t.Fatalf("codes %v", got)
	}
}

func TestModulesWithoutFilingsOrIncomeTax(t *testing.T) {
	t.Parallel()
	r := registry()
	for _, code := range []string{"XA", "XB", "XC"} {
		if _, ok := Capability[VATFilings[struct{}]](r, code); ok {
			t.Errorf("VAT filings of %s", code)
		}
		if _, ok := Capability[IncomeTax[struct{}, struct{}, struct{}]](r, code); ok {
			t.Errorf("income tax of %s", code)
		}
	}
}

func TestFindsAFormatOfAnyCountry(t *testing.T) {
	t.Parallel()
	r := registry()
	w, ok := r.Format("alpha")
	if !ok {
		t.Fatal("no alpha")
	}
	if f, err := w(nil, FormatOptions{}); err != nil || string(f.Data) != "alpha" {
		t.Fatalf("file %s %v", f.Data, err)
	}
	if _, ok := r.Format("beta"); ok {
		t.Fatal("an unknown format found")
	}
}

func TestUnitKeyOfTheCountry(t *testing.T) {
	t.Parallel()
	r := registry()
	for _, tc := range []struct {
		name, code, unit string
		want             cbc.Key
	}{
		{name: "a name the country knows", code: "xa", unit: "pc", want: "piece"},
		{name: "a name it does not know", code: "XA", unit: "box"},
		{name: "a country without unit names", code: "XB", unit: "pc"},
		{name: "a country without a module", code: "XC", unit: "pc"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if k, ok := r.UnitKey(tc.code, tc.unit); k != tc.want || ok != (tc.want != "") {
				t.Fatalf("unit %q %v", k, ok)
			}
		})
	}
}

func TestRegistrationIdentityOfTheCountry(t *testing.T) {
	t.Parallel()
	r := registry()
	for _, tc := range []struct {
		name, code string
		want       cbc.Code
	}{
		{name: "a country with one", code: "xa", want: "REG"},
		{name: "a country without one", code: "XB"},
		{name: "a country without a module", code: "XC"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if k, ok := r.RegistrationIdentity(tc.code); k != tc.want || ok != (tc.want != "") {
				t.Fatalf("identity %q %v", k, ok)
			}
		})
	}
}

func TestPaymentCodeOfTheCountry(t *testing.T) {
	t.Parallel()
	shared := PaymentCodeWriter{Format: "shared", Encode: func(p PaymentCode) (string, bool) {
		return "ANY:" + p.Number, p.Number != ""
	}}
	for _, tc := range []struct {
		name, code, ref, number string
		shared                  bool
		want                    EncodedPaymentCode
	}{
		{name: "a country with one", code: "xa", ref: "42", want: EncodedPaymentCode{Format: "local", Text: "PAY:42"}},
		{name: "a payment it refuses", code: "XA"},
		{name: "a country without one", code: "XB", ref: "42"},
		{name: "a country without a module", code: "XC", ref: "42"},
		{name: "its own format before a shared one", code: "XA", ref: "42", number: "7", shared: true, want: EncodedPaymentCode{Format: "local", Text: "PAY:42"}},
		{name: "a shared format for a payment it refuses", code: "XA", number: "7", shared: true, want: EncodedPaymentCode{Format: "shared", Text: "ANY:7"}},
		{name: "a shared format without a module", code: "XC", number: "7", shared: true, want: EncodedPaymentCode{Format: "shared", Text: "ANY:7"}},
		{name: "a payment every format refuses", code: "XC", ref: "42", shared: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := registry()
			if tc.shared {
				r.RegisterPaymentCode(shared)
			}
			got, ok := r.PaymentCode(tc.code, PaymentCode{Reference: tc.ref, Number: tc.number})
			if got != tc.want || ok != (tc.want.Text != "") {
				t.Fatalf("code %+v %v, want %+v", got, ok, tc.want)
			}
		})
	}
}

func TestRefusesToRegisterTwice(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		c    Country
	}{
		{name: "the same country", c: plain{"xb"}},
		{name: "a format another country has", c: formatted{plain: plain{"XD"}, formats: []string{"alpha"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := registry()
			defer func() {
				if recover() == nil {
					t.Fatal("registered")
				}
			}()
			r.Register(tc.c)
		})
	}
}

func TestRefusesAPaymentCodeFormatTwice(t *testing.T) {
	t.Parallel()
	for _, format := range []PaymentCodeFormat{"local", "shared"} {
		t.Run(string(format), func(t *testing.T) {
			t.Parallel()
			r := registry()
			r.RegisterPaymentCode(PaymentCodeWriter{Format: "shared"})
			defer func() {
				if recover() == nil {
					t.Fatal("registered")
				}
			}()
			r.RegisterPaymentCode(PaymentCodeWriter{Format: format})
		})
	}
}
