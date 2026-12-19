package country

import "cmp"

type FiscalizationProvider string

const FiscalizationNone FiscalizationProvider = "none"

type Capabilities struct {
	Fiscalization             FiscalizationProvider `json:"fiscalization"`
	VATFilings                bool                  `json:"vatFilings"`
	IncomeTax                 bool                  `json:"incomeTax"`
	VATThreshold              bool                  `json:"vatThreshold"`
	DailyExchangeRates        bool                  `json:"dailyExchangeRates"`
	AutomaticPaymentReference bool                  `json:"automaticPaymentReference"`
	DomesticBankLookup        bool                  `json:"domesticBankLookup"`
	PaymentQRCode             bool                  `json:"paymentQRCode"`
	VATReportingFields        bool                  `json:"vatReportingFields"`
	RegistrationGuidance      bool                  `json:"registrationGuidance"`
	InvoiceFormats            []FormatKey           `json:"invoiceFormats"`
	ReadableFormat            FormatKey             `json:"readableFormat,omitempty"`
	ExpenseFormat             FormatKey             `json:"expenseFormat,omitempty"`
	CompanyRegistry           bool                  `json:"companyRegistry"`
}

type Defaults struct {
	DocumentLanguage string
	CashRegisterName string
}

type PaymentReference struct {
	MaxLength int
	Pattern   string
}

const PaymentReferenceMaxLength = 35

const DigitsPaymentReference = `^\d*$`

func (p PaymentReference) Digits() bool { return p.Pattern == DigitsPaymentReference }

type Profile struct {
	IdentifiedPerson bool
	Capabilities     Capabilities
	Defaults         Defaults
	PaymentReference PaymentReference
}

func (r *Registry) Profile(code string) Profile {
	var p Profile
	if c, ok := r.Get(code); ok {
		p = c.Profile()
	}
	p.Capabilities.InvoiceFormats = []FormatKey{}
	for _, f := range r.Formats(code) {
		p.Capabilities.InvoiceFormats = append(p.Capabilities.InvoiceFormats, f.Key)
		if f.Read != nil && p.Capabilities.ReadableFormat == "" {
			p.Capabilities.ReadableFormat = f.Key
			if f.Write != nil {
				p.Capabilities.ExpenseFormat = f.Key
			}
		}
	}
	_, p.Capabilities.DailyExchangeRates = Capability[ExchangeRates](r, code)
	_, p.Capabilities.DomesticBankLookup = Capability[BankDirectory](r, code)
	p.Capabilities.Fiscalization = cmp.Or(p.Capabilities.Fiscalization, FiscalizationNone)
	p.Defaults.DocumentLanguage = cmp.Or(p.Defaults.DocumentLanguage, "en")
	p.Defaults.CashRegisterName = cmp.Or(p.Defaults.CashRegisterName, "Cash register")
	p.PaymentReference.MaxLength = cmp.Or(p.PaymentReference.MaxLength, PaymentReferenceMaxLength)
	return p
}
