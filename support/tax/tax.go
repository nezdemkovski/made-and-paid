package tax

import (
	"app/support/tax/countries"
	"app/support/tax/country"
	"app/support/tax/epc"
	"app/support/tax/peppol"
)

func NewRegistry() *country.Registry {
	reg := country.NewRegistry()
	countries.Register(reg)
	reg.RegisterFormat(peppol.Key, peppol.WriteOwned)
	reg.RegisterPaymentCode(country.PaymentCodeWriter{Format: epc.Format, Encode: epc.Encode})
	return reg
}
