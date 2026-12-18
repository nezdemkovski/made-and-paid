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
	LocalInvoiceFormat        FormatKey             `json:"localInvoiceFormat,omitempty"`
	CompanyRegistry           bool                  `json:"companyRegistry"`
}

type Defaults struct {
	DocumentLanguage string
	CashRegisterName string
}

type Profile struct {
	IdentifiedPerson bool
	Capabilities     Capabilities
	Defaults         Defaults
}

func (r *Registry) Profile(code string) Profile {
	var p Profile
	if c, ok := r.Get(code); ok {
		p = c.Profile()
	}
	p.Capabilities.Fiscalization = cmp.Or(p.Capabilities.Fiscalization, FiscalizationNone)
	p.Defaults.DocumentLanguage = cmp.Or(p.Defaults.DocumentLanguage, "en")
	p.Defaults.CashRegisterName = cmp.Or(p.Defaults.CashRegisterName, "Cash register")
	return p
}
