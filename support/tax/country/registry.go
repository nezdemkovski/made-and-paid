package country

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
)

type Registry struct {
	countries map[string]Country
	formats   map[FormatKey]FormatWriter
	readers   map[FormatKey]FormatReader
	payments  []PaymentCodeWriter
	paid      map[PaymentCodeFormat]bool
}

func NewRegistry() *Registry {
	return &Registry{countries: map[string]Country{}, formats: map[FormatKey]FormatWriter{}, readers: map[FormatKey]FormatReader{}, paid: map[PaymentCodeFormat]bool{}}
}

func (r *Registry) Register(c Country) {
	code := strings.ToUpper(c.Code())
	if _, ok := r.countries[code]; ok {
		panic(fmt.Sprintf("country: %s registered twice", code))
	}
	f, ok := c.(Formats)
	if ok {
		for key := range f.Formats() {
			if _, taken := r.formats[key]; taken {
				panic(fmt.Sprintf("country: format %s registered twice", key))
			}
		}
		for key, w := range f.Formats() {
			r.formats[key] = w
		}
	}
	if pc, ok := c.(PaymentCodes); ok {
		for _, w := range pc.PaymentCodes() {
			r.claimPaymentCode(w.Format)
		}
	}
	r.countries[code] = c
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

func (r *Registry) RegisterFormat(key FormatKey, w FormatWriter) {
	if _, taken := r.formats[key]; taken {
		panic(fmt.Sprintf("country: format %s registered twice", key))
	}
	r.formats[key] = w
}

func (r *Registry) Get(code string) (Country, bool) {
	c, ok := r.countries[strings.ToUpper(code)]
	return c, ok
}

func (r *Registry) Codes() []string {
	return slices.Sorted(maps.Keys(r.countries))
}

func (r *Registry) Format(key FormatKey) (FormatWriter, bool) {
	w, ok := r.formats[key]
	return w, ok
}

func (r *Registry) RegisterReader(key FormatKey, reader FormatReader) {
	if _, taken := r.readers[key]; taken {
		panic(fmt.Sprintf("country: format reader %s registered twice", key))
	}
	r.readers[key] = reader
}

func (r *Registry) Reader(key FormatKey) (FormatReader, bool) {
	reader, ok := r.readers[key]
	return reader, ok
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

func (r *Registry) RegistrationIdentity(code string) (cbc.Code, bool) {
	i, ok := Capability[Identities](r, code)
	if !ok {
		return "", false
	}
	return i.RegistrationIdentity(), true
}

func (r *Registry) LocalTotals(code string, inv *bill.Invoice, to currency.Code) (LocalTotals, bool, error) {
	l, ok := Capability[LocalCurrency](r, code)
	if !ok {
		return LocalTotals{}, false, nil
	}
	t, err := l.LocalTotals(inv, to)
	return t, true, err
}
