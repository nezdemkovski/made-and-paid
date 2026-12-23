package country

import (
	"context"
	"errors"
	"slices"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/tax"
	"github.com/invopop/gobl/uuid"
	"go.laravel.com/date"

	"app/support/tax/decimal"
)

var ErrUnknownForm = errors.New("country: unknown form")

type InputError struct {
	Location string
	Message  string
	Value    any
}

func (e *InputError) Error() string { return "country: " + e.Location + ": " + e.Message }

type Country interface {
	Code() string
	Profile() Profile
}

type File struct {
	ContentType string
	Data        []byte
}

type Kind string

const (
	Issued   Kind = "issued"
	Received Kind = "received"
)

type Form string

const (
	FormReturn           Form = "vat-return"
	FormControlStatement Form = "control-statement"
	FormRecapitulative   Form = "recapitulative-statement"
)

type VATRow struct {
	Rate num.Percentage
	Base decimal.Money
	VAT  decimal.Money
}

type VATDocument struct {
	VATPayer          bool
	Kind              Kind
	ID                int
	Number            string
	Date              string
	PartyName         string
	PartyVatNo        string
	PartyCountry      string
	ReverseCharge     bool
	ReverseChargeCode string
	DeductionPercent  *int
	Rows              []VATRow
}

type Period struct {
	Year    int
	Month   int
	Quarter int
}

type VATIssue struct {
	Code    string
	Omitted bool
}

type VATSummary struct {
	OutputVAT       decimal.Money
	Deduction       decimal.Money
	Result          decimal.Money
	EUServices      decimal.Money
	OwnTax          decimal.Money
	ExcessDeduction decimal.Money
	Forms           []Form
}

type VATProfileDefaults struct {
	LegalPerson       bool
	ReverseChargeCode string
}

type VATFilingsInput struct {
	Documents        []VATDocument
	IdentifiedPerson bool
}

type Filer struct {
	LegalPerson       bool
	Name              string
	FullName          string
	VatNo             string
	Street            string
	City              string
	Zip               string
	Email             string
	Phone             string
	TaxOffice         string
	TaxOfficeBranch   string
	ActivityCode      string
	ReverseChargeCode string
}

type VATFormOptions struct {
	VATFilingsInput
	Form    Form
	Period  Period
	FiledOn string
	Filer   Filer
}

type VATFilings interface {
	Country
	VATFilingForms() []Form
	VATFilingProfileDefaults(name string) VATProfileDefaults
	ValidVATFilingID(vatNo string) bool
	VATFilingIssues(d VATDocument) []VATIssue
	SummarizeVATFilings(in VATFilingsInput) VATSummary
	VATFilingOverview(in VATFilingsInput) VATOverview
	WriteVATFiling(opts VATFormOptions) (File, error)
}

type VATOverview struct {
	DocumentColumns []string
	Documents       []VATOverviewDocument
	ReturnRows      []VATOverviewRow
}

type VATOverviewDocument struct {
	Labels           []string
	DeductionPercent *int
	Amounts          []decimal.Money
}

type VATOverviewRow struct {
	Number string
	Label  string
	Base   *int64
	Tax    *int64
}

type IncomeTaxInput[S any] struct {
	Year            int
	Months          int
	Income          []decimal.Money
	Expenses        []decimal.Money
	CurrentIncome   []decimal.Money
	CurrentExpenses []decimal.Money
	Settings        S
}

type Levy string

const (
	LevySocial    Levy = "social"
	LevyHealth    Levy = "health"
	LevyIncomeTax Levy = "income_tax"
)

type IncomeTaxRow struct {
	Kind         Levy
	Due          decimal.Money
	Paid         decimal.Money
	Balance      decimal.Money
	Difference   decimal.Money
	Underpayment decimal.Money
}

type IncomeTaxEstimate[D any] struct {
	Income   decimal.Money
	Expenses decimal.Money
	Profit   decimal.Money
	Rows     []IncomeTaxRow
	Details  D
}

type TaxYear[D any] struct {
	Years         []int
	AdvanceMonths []int
	Details       D
}

type IncomeTaxYears interface {
	Country
	IncomeTaxYears() []int
}

type IncomeTax[S, E any] interface {
	IncomeTaxYears
	EstimateIncomeTax(in IncomeTaxInput[S]) (IncomeTaxEstimate[E], error)
	IncomeTaxYear(year int) TaxYear[any]
}

func (r *Registry) IncomeTaxCovers(code string, year int) bool {
	it, ok := Capability[IncomeTaxYears](r, code)
	return ok && slices.Contains(it.IncomeTaxYears(), year)
}

type FormatKey string

type Advance struct {
	Number, Reference string
	Total             num.Amount
	ExchangeRate      num.Amount
	Rows, LocalRows   []VATRow
}

func DocumentUUID(identity string) uuid.UUID {
	const oidNamespace uuid.UUID = "6ba7b812-9dad-11d1-80b4-00c04fd430c8"
	return uuid.V5(oidNamespace, []byte(identity))
}

type FormatOptions struct {
	UUID      uuid.UUID
	UnitNames []string
	Advances  []Advance
}

type FormatWriter func(inv *bill.Invoice, options FormatOptions) (File, error)

type Format struct {
	Key         FormatKey
	Suffix      string
	ContentType string
	Archive     string
	Write       FormatWriter
	Read        FormatReader
}

func (f Format) FileName(name string) string { return name + f.Suffix }

type Formats interface {
	Country
	Formats() []Format
}

type PaymentCode struct {
	Name      string
	IBAN      string
	BIC       string
	Account   string
	Amount    num.Amount
	Currency  string
	Reference string
	Message   string
	Number    string
	Advance   bool
}

type PaymentCodeFormat string

type PaymentCodeEncoder func(p PaymentCode) (string, bool)

type PaymentCodeWriter struct {
	Format PaymentCodeFormat
	Encode PaymentCodeEncoder
}

type EncodedPaymentCode struct {
	Format PaymentCodeFormat
	Text   string
}

type PaymentCodes interface {
	Country
	PaymentCodes() []PaymentCodeWriter
}

type Units interface {
	Country
	UnitKey(name string) (cbc.Key, bool)
	UnitName(key cbc.Key) (string, bool)
}

type LocalTotals struct {
	Taxes   *tax.Total
	Sum     num.Amount
	Tax     num.Amount
	Payable num.Amount
}

type LocalCurrency interface {
	Country
	LocalTotals(inv *bill.Invoice, to currency.Code) (LocalTotals, error)
	LocalSettlement(inv *bill.Invoice, to currency.Code, balance VATRow, advances []Advance) (VATRow, error)
}

type ExchangeRate struct {
	PublishedOn date.Date
	Rate        *num.Amount
}

var ErrNoExchangeRate = errors.New("country: no exchange rate for the day")

type ExchangeRates interface {
	Country
	ExchangeRateOn(ctx context.Context, currency string, day date.Date) (ExchangeRate, error)
}

type BankAccount struct {
	Number string `json:"number"`
	IBAN   string `json:"iban"`
	BIC    string `json:"swift_bic"`
	Valid  bool   `json:"valid"`
}

type BankDirectory interface {
	Country
	DomesticBankAccount(number string) (BankAccount, bool)
}

type SupplyNote string

const (
	SupplyNoteNone          SupplyNote = ""
	SupplyNoteReverseCharge SupplyNote = "reverse_charge"
	SupplyNoteExemptEUGoods SupplyNote = "exempt_eu_goods"
	SupplyNoteTriangulation SupplyNote = "triangulation"
)

type SupplyNotes interface {
	Country
	IssuedSupplyNote(d VATDocument) SupplyNote
}

func (r *Registry) IssuedSupplyNote(code string, d VATDocument) SupplyNote {
	if d.Kind != Issued || !d.ReverseCharge {
		return SupplyNoteNone
	}
	if notes, ok := Capability[SupplyNotes](r, code); ok {
		if note := notes.IssuedSupplyNote(d); note != SupplyNoteNone {
			return note
		}
	}
	return SupplyNoteReverseCharge
}
