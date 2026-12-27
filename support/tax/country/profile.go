package country

import (
	"cmp"
	"regexp"
	"unicode/utf8"
)

type FiscalizationProvider string

const FiscalizationNone FiscalizationProvider = "none"

type Capabilities struct {
	AccountingReports         []AccountingReport    `json:"accountingReports"`
	EUPurchaseClassification  bool                  `json:"euPurchaseClassification"`
	TurnoverExclusion         bool                  `json:"turnoverExclusion"`
	Fiscalization             FiscalizationProvider `json:"fiscalization"`
	VATFilings                bool                  `json:"vatFilings"`
	IncomeTax                 bool                  `json:"incomeTax"`
	VATThreshold              bool                  `json:"vatThreshold"`
	DocumentArchive           bool                  `json:"documentArchive"`
	ExchangeRateSource        string                `json:"exchangeRateSource,omitempty"`
	MonthlyExchangeRates      bool                  `json:"monthlyExchangeRates"`
	DailyExchangeRates        bool                  `json:"dailyExchangeRates"`
	AutomaticPaymentReference bool                  `json:"automaticPaymentReference"`
	IBANBankLookup            bool                  `json:"ibanBankLookup"`
	DomesticBankLookup        bool                  `json:"domesticBankLookup"`
	PaymentQRCode             bool                  `json:"paymentQRCode"`
	CrossBorderGoods          bool                  `json:"crossBorderGoods"`
	VATDeduction              bool                  `json:"vatDeduction"`
	VATReportingFields        bool                  `json:"vatReportingFields"`
	RegistrationGuidance      bool                  `json:"registrationGuidance"`
	InvoiceFormats            []FormatKey           `json:"invoiceFormats"`
	ReadableFormat            FormatKey             `json:"readableFormat,omitempty"`
	ExpenseFormat             FormatKey             `json:"expenseFormat,omitempty"`
	CompanyRegistry           bool                  `json:"companyRegistry"`
	SmallBusinessExemption    bool                  `json:"smallBusinessExemption"`
	BuyerReference            bool                  `json:"buyerReference"`
	PaymentAdjustment         *PaymentAdjustment    `json:"paymentAdjustment,omitempty"`
}

type PaymentAdjustment struct {
	Currency string `json:"currency"`
	Limit    string `json:"limit"`
}

type Defaults struct {
	DocumentLanguage string
	CashRegisterName string
}

type PaymentReference struct {
	MaxLength int
	Pattern   string
}

func (p PaymentReference) Accepts(reference string) bool {
	if utf8.RuneCountInString(reference) > p.MaxLength {
		return false
	}
	return p.Pattern == "" || regexp.MustCompile(p.Pattern).MatchString(reference)
}

const PaymentReferenceMaxLength = 35

type InvoiceRules struct {
	IssueAdvancesToday           bool
	UnspecifiedAdvance           bool
	DomesticReverseChargeBuyerID bool
	PrintCorrectionReference     bool
	ReportGoodsDestination       bool
	DefaultSupplyToIssueDate     bool
}

type Profile struct {
	Invoice          InvoiceRules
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
	p.Capabilities.AccountingReports = []AccountingReport{}
	if provider, ok := Capability[Accounting](r, code); ok {
		for _, report := range provider.AccountingReports() {
			switch report {
			case GermanVATWorksheet, DATEV, GermanCashLedger:
				p.Capabilities.AccountingReports = append(p.Capabilities.AccountingReports, report)
			}
		}
	}
	p.Capabilities.InvoiceFormats = []FormatKey{}
	for _, f := range r.Formats(code) {
		p.Capabilities.InvoiceFormats = append(p.Capabilities.InvoiceFormats, f.Key)
		if f.Read != nil && p.Capabilities.ReadableFormat == "" {
			p.Capabilities.ReadableFormat = f.Key
		}
		p.Capabilities.BuyerReference = p.Capabilities.BuyerReference || f.BuyerReference
		if f.Expenses && f.Read != nil && f.Write != nil && p.Capabilities.ExpenseFormat == "" {
			p.Capabilities.ExpenseFormat = f.Key
		}
	}
	_, p.Capabilities.CrossBorderGoods = Capability[GoodsProvider](r, code)
	daily, hasDaily := Capability[ExchangeRates](r, code)
	monthly, hasMonthly := Capability[MonthlyExchangeRates](r, code)
	p.Capabilities.DailyExchangeRates = hasDaily
	p.Capabilities.MonthlyExchangeRates = hasMonthly
	p.Capabilities.ExchangeRateSource = ""
	if hasDaily {
		p.Capabilities.ExchangeRateSource = daily.ExchangeRateSource()
	} else if hasMonthly {
		p.Capabilities.ExchangeRateSource = monthly.ExchangeRateSource()
	}
	_, directory := Capability[BankDirectory](r, code)
	p.Capabilities.DomesticBankLookup = directory && !p.Capabilities.IBANBankLookup
	p.Capabilities.Fiscalization = cmp.Or(p.Capabilities.Fiscalization, FiscalizationNone)
	p.Defaults.DocumentLanguage = cmp.Or(p.Defaults.DocumentLanguage, "en")
	p.Defaults.CashRegisterName = cmp.Or(p.Defaults.CashRegisterName, "Cash register")
	p.PaymentReference.MaxLength = cmp.Or(p.PaymentReference.MaxLength, PaymentReferenceMaxLength)
	return p
}
