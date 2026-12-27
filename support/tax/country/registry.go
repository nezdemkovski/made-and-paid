package country

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"go.laravel.com/date"
)

type Registry struct {
	countries map[string]Country
	formats   map[FormatKey]Format
	archives  map[string]bool
	shared    []Format
	payments  []PaymentCodeWriter
	paid      map[PaymentCodeFormat]bool
	faults    map[string]Fault
}

func NewRegistry() *Registry {
	return &Registry{countries: map[string]Country{}, formats: map[FormatKey]Format{}, archives: map[string]bool{}, paid: map[PaymentCodeFormat]bool{}, faults: map[string]Fault{}}
}

func (r *Registry) Register(c Country) {
	code := strings.ToUpper(c.Code())
	if _, ok := r.countries[code]; ok {
		panic(fmt.Sprintf("country: %s registered twice", code))
	}
	if f, ok := c.(Formats); ok {
		for _, format := range f.Formats() {
			r.claimFormat(format)
		}
	}
	if pc, ok := c.(PaymentCodes); ok {
		for _, w := range pc.PaymentCodes() {
			r.claimPaymentCode(w.Format)
		}
	}
	if f, ok := c.(Faults); ok {
		for rule, fault := range f.Faults() {
			if _, taken := r.faults[rule]; taken {
				panic(fmt.Sprintf("country: fault rule %s registered twice", rule))
			}
			r.faults[rule] = fault
		}
	}
	r.countries[code] = c
}

func (r *Registry) Fault(rule string) (Fault, bool) {
	f, ok := r.faults[rule]
	return f, ok
}

func (r *Registry) RegisterPaymentCode(w PaymentCodeWriter) {
	r.claimPaymentCode(w.Format)
	r.payments = append(r.payments, w)
}

func (r *Registry) claimPaymentCode(format PaymentCodeFormat) {
	if r.paid[format] {
		panic(fmt.Sprintf("country: payment code %s registered twice", format))
	}
	r.paid[format] = true
}

func (r *Registry) paymentCodes(code string) []PaymentCodeWriter {
	pc, ok := Capability[PaymentCodes](r, code)
	if !ok {
		return r.payments
	}
	return slices.Concat(pc.PaymentCodes(), r.payments)
}

func (r *Registry) RegisterFormat(f Format) {
	r.claimFormat(f)
	r.shared = append(r.shared, f)
}

func (r *Registry) claimFormat(f Format) {
	if _, taken := r.formats[f.Key]; taken {
		panic(fmt.Sprintf("country: format %s registered twice", f.Key))
	}
	if f.Archive != "" && r.archives[f.Archive] {
		panic(fmt.Sprintf("country: archive %s registered twice", f.Archive))
	}
	r.formats[f.Key] = f
	if f.Archive != "" {
		r.archives[f.Archive] = true
	}
}

func (r *Registry) Get(code string) (Country, bool) {
	c, ok := r.countries[strings.ToUpper(code)]
	return c, ok
}

func (r *Registry) Codes() []string {
	return slices.Sorted(maps.Keys(r.countries))
}

func (r *Registry) Format(key FormatKey) (Format, bool) {
	f, ok := r.formats[key]
	return f, ok
}

func (r *Registry) Formats(code string) []Format {
	f, ok := Capability[Formats](r, code)
	if !ok {
		return slices.Clone(r.shared)
	}
	return slices.Concat(f.Formats(), r.shared)
}

func (r *Registry) Archives(code string) []string {
	var archives []string
	for _, f := range r.Formats(code) {
		if f.Archive != "" {
			archives = append(archives, f.Archive)
		}
	}
	return archives
}

func (r *Registry) ArchivedFormat(archive string) (Format, bool) {
	for _, f := range r.formats {
		if archive != "" && f.Archive == archive {
			return f, true
		}
	}
	return Format{}, false
}

func (r *Registry) AllFormats() []Format {
	return slices.SortedFunc(maps.Values(r.formats), func(a, b Format) int { return strings.Compare(string(a.Key), string(b.Key)) })
}

func Capability[T any](r *Registry, code string) (T, bool) {
	c, _ := r.Get(code)
	t, ok := c.(T)
	return t, ok
}

func (r *Registry) UnitKey(code, name string) (cbc.Key, bool) {
	u, ok := Capability[Units](r, code)
	if !ok {
		return "", false
	}
	return u.UnitKey(name)
}

func (r *Registry) PaymentCode(code string, p PaymentCode) (EncodedPaymentCode, bool) {
	for _, w := range r.paymentCodes(code) {
		if text, ok := w.Encode(p); ok {
			return EncodedPaymentCode{Format: w.Format, Text: text}, true
		}
	}
	return EncodedPaymentCode{}, false
}

func (r *Registry) LocalTotals(code string, inv *bill.Invoice, to currency.Code) (LocalTotals, bool, error) {
	l, ok := Capability[LocalCurrency](r, code)
	if !ok {
		return LocalTotals{}, false, nil
	}
	t, err := l.LocalTotals(inv, to)
	return t, true, err
}

func (r *Registry) ExchangeRateOn(ctx context.Context, code, currency string, day date.Date) (ExchangeRate, error) {
	e, ok := Capability[ExchangeRates](r, code)
	if !ok {
		return ExchangeRate{}, ErrNoExchangeRate
	}
	return e.ExchangeRateOn(ctx, currency, day)
}

func (r *Registry) DomesticBankAccount(code, number string, today date.Date) (BankAccount, bool) {
	d, ok := Capability[BankDirectory](r, code)
	if !ok {
		return BankAccount{}, false
	}
	return d.DomesticBankAccount(number, today)
}
