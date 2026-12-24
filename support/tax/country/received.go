package country

import (
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/num"
)

type FormatReader func([]byte) (*ReceivedInvoice, bool)

type ReceivedParty struct {
	Name           string
	RegistrationNo *string
	VatNo          *string
	Street         *string
	City           *string
	Zip            *string
	Country        *string
}

type ReceivedInvoice struct {
	Number                *string
	IssuedOn              *cal.Date
	TaxableFulfillmentDue *cal.Date
	DueOn                 *cal.Date
	PaymentReference      *string
	Currency              string
	ExchangeRate          num.Amount
	VatApplicable         bool
	Supplier              *ReceivedParty
	BankAccountNumber     *string
	IBAN                  *string
	SwiftBIC              *string
	Lines                 []ReceivedLine
	Total                 *num.Amount
	VatTotal              *num.Amount
}

type ReceivedLine struct {
	OutsideVAT bool
	Name       string
	Quantity   num.Amount
	UnitName   string
	UnitPrice  num.Amount
	VatRate    num.Amount
}
