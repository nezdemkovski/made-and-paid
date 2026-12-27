package country

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/num"
	"go.laravel.com/date"
)

type plain struct{ code string }

func (p plain) Code() string   { return p.code }
func (plain) Profile() Profile { return Profile{} }

type formatted struct {
	plain
	formats []string
}

func (formatted) Profile() Profile {
	return Profile{Defaults: Defaults{DocumentLanguage: "de"}}
}

func (formatted) DomesticBankAccount(number string, _ date.Date) (BankAccount, bool) {
	return BankAccount{Number: number, IBAN: "XA00" + number, Valid: true}, number != ""
}

func (f formatted) Formats() []Format {
	out := []Format{}
	for _, k := range f.formats {
		out = append(out, Format{Key: FormatKey(k), Write: func(*bill.Invoice, FormatOptions) (File, error) {
			return File{ContentType: "text/plain", Data: []byte(k)}, nil
		}})
	}
	return out
}

type described struct {
	plain
	format Format
}

func (d described) Formats() []Format { return []Format{d.format} }

func (formatted) UnitKey(name string) (cbc.Key, bool) {
	if name != "pc" {
		return "", false
	}
	return "piece", true
}
func (formatted) UnitName(cbc.Key) (string, bool) { return "", false }

func (formatted) ExchangeRateSource() string { return "Bank" }

func (formatted) ExchangeRateOn(_ context.Context, currency string, day date.Date) (ExchangeRate, error) {
	if currency != "EUR" {
		return ExchangeRate{}, ErrNoExchangeRate
	}
	rate := num.MakeAmount(2451, 2)
	return ExchangeRate{PublishedOn: day, Rate: &rate}, nil
}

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
	r.RegisterFormat(Format{Key: "omega", Archive: "omega.zip"})
	return r
}

func TestANewFormatReachesItsCountryWithoutOtherChanges(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	r.RegisterFormat(Format{Key: "shared", Suffix: "-shared.xml", Archive: "shared.zip"})
	r.Register(described{plain{"XN"}, Format{
		Key: "novel", Suffix: ".nvl", ContentType: "application/novel+xml", Archive: "novel.zip", BuyerReference: true,
		Read:  func([]byte) (*ReceivedInvoice, bool) { return &ReceivedInvoice{}, true },
		Write: func(*bill.Invoice, FormatOptions) (File, error) { return File{}, nil },
	}})
	r.Register(plain{"XB"})

	caps := r.Profile("xn").Capabilities
	if fmt.Sprint(caps.InvoiceFormats) != "[novel shared]" || caps.ReadableFormat != "novel" || caps.ExpenseFormat != "" || !caps.BuyerReference {
		t.Errorf("capabilities %+v", caps)
	}
	if got := r.Archives("XN"); fmt.Sprint(got) != "[novel.zip shared.zip]" {
		t.Errorf("archives %v", got)
	}
	f, ok := r.ArchivedFormat("novel.zip")
	if !ok || f.Key != "novel" || f.FileName("2026-0001") != "2026-0001.nvl" || f.ContentType != "application/novel+xml" {
		t.Errorf("archived format %+v %v", f, ok)
	}

	other := r.Profile("XB").Capabilities
	if fmt.Sprint(other.InvoiceFormats) != "[shared]" || other.ReadableFormat != "" || other.BuyerReference {
		t.Errorf("another country got %+v", other)
	}
	if got := r.Archives("XB"); fmt.Sprint(got) != "[shared.zip]" {
		t.Errorf("another country archives %v", got)
	}
}

func TestProfileFollowsTheRegisteredModule(t *testing.T) {
	t.Parallel()
	r := registry()
	base := Profile{
		Capabilities:     Capabilities{Fiscalization: FiscalizationNone, AccountingReports: []AccountingReport{}, InvoiceFormats: []FormatKey{"omega"}},
		Defaults:         Defaults{DocumentLanguage: "en", CashRegisterName: "Cash register"},
		PaymentReference: PaymentReference{MaxLength: PaymentReferenceMaxLength},
	}
	for _, code := range []string{"XB", "XC", ""} {
		if got := r.Profile(code); !reflect.DeepEqual(got, base) {
			t.Errorf("%s: got %+v, want %+v", code, got, base)
		}
	}
	want := base
	want.Capabilities.InvoiceFormats = []FormatKey{"zeta", "alpha", "omega"}
	want.Capabilities.DomesticBankLookup = true
	want.Capabilities.DailyExchangeRates = true
	want.Capabilities.ExchangeRateSource = "Bank"
	want.Defaults.DocumentLanguage = "de"
	if got := r.Profile("xa"); !reflect.DeepEqual(got, want) {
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
		if _, ok := Capability[VATFilings](r, code); ok {
			t.Errorf("VAT filings of %s", code)
		}
		if _, ok := Capability[IncomeTaxYears](r, code); ok {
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
	if f, err := w.Write(nil, FormatOptions{}); err != nil || string(f.Data) != "alpha" {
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
		{name: "an archive another format has", c: described{plain{"XD"}, Format{Key: "psi", Archive: "omega.zip"}}},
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

func TestExchangeRatesComeFromTheIssuersCountry(t *testing.T) {
	t.Parallel()
	r := registry()
	day, _ := date.Parse("2026-11-03")
	got, err := r.ExchangeRateOn(context.Background(), "xa", "EUR", day)
	if err != nil || got.Rate.String() != "24.51" || got.PublishedOn != day {
		t.Errorf("XA: got %+v, %v", got, err)
	}
	if got, err := r.ExchangeRateOn(context.Background(), "XB", "EUR", day); !errors.Is(err, ErrNoExchangeRate) {
		t.Errorf("XB has no exchange rates, got %+v, %v", got, err)
	}
}

func TestDomesticBankAccountsComeFromTheIssuersCountry(t *testing.T) {
	t.Parallel()
	r := registry()
	if got, ok := r.DomesticBankAccount("xa", "123", date.Date{}); !ok || got.IBAN != "XA00123" {
		t.Errorf("XA: got %+v, %v", got, ok)
	}
	if got, ok := r.DomesticBankAccount("XB", "123", date.Date{}); ok {
		t.Errorf("XB has no bank directory, got %+v", got)
	}
}
