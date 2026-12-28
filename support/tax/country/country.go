package country

import (
	"context"
	"errors"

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

type AnnualTurnoverRule string

const GermanSmallBusiness AnnualTurnoverRule = "de-small-business"

type AnnualTurnover interface {
	AnnualTurnoverRule() AnnualTurnoverRule
}

type AccountingReport string

const (
	GermanVATWorksheet AccountingReport = "de-vat"
	DATEV              AccountingReport = "datev"
	GermanCashLedger   AccountingReport = "de-eur"
)

type Accounting interface {
	AccountingReports() []AccountingReport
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

type VATTreatment string

const (
	VATExport                 VATTreatment = "export"
	VATIntraCommunity         VATTreatment = "intra-community"
	VATExemptWithoutDeduction VATTreatment = "exempt-without-deduction"
)

type VATCodeBase struct {
	Rate num.Percentage `json:"rate"`
	VAT  decimal.Money  `json:"vat"`
	Code string         `json:"code"`
	Base decimal.Money  `json:"base"`
}

type VATDocument struct {
	Correction           bool
	AdjustmentNotifiedOn string
	CodeBases            []VATCodeBase
	DomesticRC           bool
	SupplyCount          int
	SpecialService       bool
	FilingDate           string
	ExemptPart           decimal.Money
	MixedZeroTreatment   bool
	ZeroTreatment        VATTreatment
	VATPayer             bool
	Kind                 Kind
	ID                   int
	Number               string
	Date                 string
	PartyName            string
	PartyVatNo           string
	PartyCountry         string
	ReverseCharge        bool
	ReverseChargeCode    string
	DeductionPercent     *int
	VATCarLimit          bool
	CarUseDated          bool
	VATCoefficient       *int
	Rows                 []VATRow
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

type VATRecapReview struct {
	MissingNotification bool   `json:"missing_notification"`
	Row                 int    `json:"row"`
	Code                string `json:"code"`
	Count               int    `json:"count"`
	Value               int64  `json:"value,string"`
}

type VATSummary struct {
	RecapReviews         []VATRecapReview
	AdjustmentOnly       bool
	HasRoundedReturnData bool
	NegativeHalfTie      bool
	SettlementChange     decimal.Money
	TravellerRefunds     decimal.Money
	OutputVAT            decimal.Money
	Deduction            decimal.Money
	Result               decimal.Money
	EUServices           decimal.Money
	OwnTax               decimal.Money
	ExcessDeduction      decimal.Money
	Forms                []Form
}

type VATProfileDefaults struct {
	LegalPerson       bool
	ReverseChargeCode string
}

type VATSettlement struct {
	Coefficient   int   `json:"coefficient,string" db:"coefficient"`
	PreviousBase  int64 `json:"previous_base,string" db:"previous_base"`
	PreviousClaim int64 `json:"previous_claim,string" db:"previous_claim"`
	Adjustment    int64 `json:"adjustment,string" db:"adjustment"`
}

type VATFilingsInput struct {
	RecapDocuments   []VATDocument
	Supplement       *VATSupplement
	CommissionedCars []VATDocument
	Settlement       *VATSettlement
	TravellerRefunds decimal.Money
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

type VATRestriction string

type VATFormOptions struct {
	EarlierDocuments []VATDocument
	VATFilingsInput
	Form    Form
	Period  Period
	FiledOn string
	Filer   Filer
}

type VATFilings interface {
	Country
	VATFilingForms() []Form
	VATFilingRestrictions(opts VATFormOptions) map[Form]VATRestriction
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

type FormatKey string

const MetaSmallBusiness cbc.Key = "small-business"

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
	DeliverToBuyer bool
	UUID           uuid.UUID
	UnitNames      []string
	Advances       []Advance
}

type FormatWriter func(inv *bill.Invoice, options FormatOptions) (File, error)

type Format struct {
	Key            FormatKey
	Suffix         string
	ContentType    string
	Archive        string
	Write          FormatWriter
	Read           FormatReader
	Expenses       bool
	EmbedInPDF     bool
	BuyerReference bool
	SingleDelivery bool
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

type MonthlyExchangeRates interface {
	Country
	ExchangeRateSource() string
	MonthlyRate(ctx context.Context, day date.Date, local, foreign string) (num.Amount, error)
}

type PaymentRate struct {
	Provider     string
	PublishedOn  date.Date
	UnitsPerEuro num.Amount
}

type PaymentExchangeRates interface {
	Country
	PaymentRateOn(context.Context, string, date.Date) (PaymentRate, error)
}

type ExchangeRates interface {
	Country
	ExchangeRateSource() string
	ExchangeRateOn(ctx context.Context, currency string, day date.Date) (ExchangeRate, error)
}

type BankAccount struct {
	Name   string `json:"name,omitempty"`
	Number string `json:"number"`
	IBAN   string `json:"iban"`
	BIC    string `json:"swift_bic"`
	Valid  bool   `json:"valid"`
}

type BankDirectory interface {
	Country
	DomesticBankAccount(number string, today date.Date) (BankAccount, bool)
}

type VATSupplement struct {
	ImportStandardBase int64 `json:"import_standard_base,string" db:"import_standard_base"`
	ImportStandardTax  int64 `json:"import_standard_tax,string" db:"import_standard_tax"`
	ImportReducedBase  int64 `json:"import_reduced_base,string" db:"import_reduced_base"`
	ImportReducedTax   int64 `json:"import_reduced_tax,string" db:"import_reduced_tax"`
	VehicleBase        int64 `json:"vehicle_base,string" db:"vehicle_base"`
	VehicleTax         int64 `json:"vehicle_tax,string" db:"vehicle_tax"`
	AdditionalTax      int64 `json:"additional_tax,string" db:"additional_tax"`
	CustomsBase        int64 `json:"customs_base,string" db:"customs_base"`
	CustomsClaim       int64 `json:"customs_claim,string" db:"customs_claim"`
	StandardBase       int64 `json:"standard_base,string" db:"standard_base"`
	StandardClaim      int64 `json:"standard_claim,string" db:"standard_claim"`
	ReducedBase        int64 `json:"reduced_base,string" db:"reduced_base"`
	ReducedClaim       int64 `json:"reduced_claim,string" db:"reduced_claim"`
	Correction         int64 `json:"correction,string" db:"correction"`
	AssetChange        int64 `json:"asset_change,string" db:"asset_change"`
}

type SupplyNote string

const (
	SupplyNoteNone              SupplyNote = ""
	SupplyNoteReverseCharge     SupplyNote = "reverse_charge"
	SupplyNoteExemptExportGoods SupplyNote = "exempt_export_goods"
	SupplyNoteExemptMixedGoods  SupplyNote = "exempt_mixed_goods"
	SupplyNoteExemptEUGoods     SupplyNote = "exempt_eu_goods"
	SupplyNoteTriangulation     SupplyNote = "triangulation"
)

type SupplyNotes interface {
	Country
	IssuedSupplyNote(d VATDocument) SupplyNote
}

func (r *Registry) IssuedSupplyNote(code string, d VATDocument) SupplyNote {
	if d.Kind != Issued || !d.ReverseCharge && d.ZeroTreatment != VATIntraCommunity && d.ZeroTreatment != VATExport {
		return SupplyNoteNone
	}
	if notes, ok := Capability[SupplyNotes](r, code); ok {
		return notes.IssuedSupplyNote(d)
	}
	if !d.ReverseCharge {
		return SupplyNoteNone
	}
	return SupplyNoteReverseCharge
}
