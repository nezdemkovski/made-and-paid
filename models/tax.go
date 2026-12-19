package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type AccountingType string

const (
	AccountingFlatTax     AccountingType = "flat_tax"
	AccountingFlatRate    AccountingType = "flat_rate"
	AccountingSingleEntry AccountingType = "single_entry"
	AccountingDoubleEntry AccountingType = "double_entry"
)

var AccountingTypes = []AccountingType{AccountingFlatTax, AccountingFlatRate, AccountingSingleEntry, AccountingDoubleEntry}

type FlatTaxBand string

const (
	FlatTaxFirst  FlatTaxBand = "first"
	FlatTaxSecond FlatTaxBand = "second"
	FlatTaxThird  FlatTaxBand = "third"
)

var FlatTaxBands = []FlatTaxBand{FlatTaxFirst, FlatTaxSecond, FlatTaxThird}

type OssMode string

const (
	OssUnderLimit OssMode = "under_limit"
	OssOverLimit  OssMode = "over_limit"
)

var OssModes = []OssMode{OssUnderLimit, OssOverLimit}

type TaxKind string

const (
	TaxSocial    TaxKind = "social"
	TaxHealth    TaxKind = "health"
	TaxIncomeTax TaxKind = "income_tax"
)

var FlatRates = []int{80, 60, 40, 30}

const DefaultFlatRate = 60

type TaxReturnDetails struct {
	FirstName         *string `json:"first_name,omitempty"`
	LastName          *string `json:"last_name,omitempty"`
	BirthName         *string `json:"birth_name,omitempty"`
	Title             *string `json:"title,omitempty"`
	Street            *string `json:"street,omitempty"`
	HouseNumber       *string `json:"house_number,omitempty"`
	OrientationNumber *string `json:"orientation_number,omitempty"`
	City              *string `json:"city,omitempty"`
	Zip               *string `json:"zip,omitempty"`
	Phone             *string `json:"phone,omitempty"`
	Email             *string `json:"email,omitempty"`
}

type TaxPreparer struct {
	FirstName *string `json:"first_name,omitempty"`
	LastName  *string `json:"last_name,omitempty"`
	Phone     *string `json:"phone,omitempty"`
}

type TaxSettings struct {
	model.Model

	ID                         int64                     `json:"-"`
	AccountID                  int64                     `json:"-"`
	AccountingType             AccountingType            `json:"accounting_type"`
	FlatRate                   *int                      `json:"flat_rate"`
	FlatTaxBand                *FlatTaxBand              `json:"flat_tax_band"`
	OssMode                    OssMode                   `json:"oss_mode"`
	TaxOffice                  *string                   `json:"tax_office"`
	MainActivity               *string                   `json:"main_activity"`
	DataBoxNumber              *string                   `json:"data_box_number"`
	Nationality                string                    `json:"nationality"`
	AccountingSoftware         *string                   `json:"accounting_software"`
	FiscalYearStartMonth       int                       `json:"fiscal_year_start_month"`
	TaxReturnUseBillingDetails bool                      `json:"tax_return_use_billing_details"`
	TaxReturnDetails           db.JSON[TaxReturnDetails] `json:"tax_return_details"`
	TaxPreparer                db.JSON[TaxPreparer]      `json:"tax_preparer"`
	CreatedAt                  time.Time                 `json:"-"`
	UpdatedAt                  time.Time                 `json:"-"`
}

func (TaxSettings) TableName() string { return "tax_settings" }

type TaxAdvance struct {
	Month        int             `json:"month"`
	Social       numeric.Decimal `json:"social"`
	Health       numeric.Decimal `json:"health"`
	IncomeTax    numeric.Decimal `json:"income_tax"`
	SideActivity bool            `json:"side_activity"`
	Inactive     bool            `json:"inactive,omitempty"`
	InsuredLeave bool            `json:"insured_leave,omitempty"`
}

func (a *TaxAdvance) Rules() validation.Rules {
	return validation.For(a,
		rule.Field(&a.Month, rule.Required, rule.Between(1, 12)),
		rule.Field(&a.Social, rule.Min(0)),
		rule.Field(&a.Health, rule.Min(0)),
		rule.Field(&a.IncomeTax, rule.Min(0)),
	)
}

type TaxMortgage struct {
	Amount            numeric.Decimal `json:"amount"`
	Months            int             `json:"months"`
	AcquiredAfter2021 bool            `json:"acquired_after_2021"`
}

func (m *TaxMortgage) Rules() validation.Rules {
	return validation.For(m,
		rule.Field(&m.Amount, rule.Min(0)),
		rule.Field(&m.Months, rule.Between(0, 12)),
	)
}

type TaxDeductions struct {
	Gifts         []numeric.Decimal `json:"gifts"`
	Mortgages     []TaxMortgage     `json:"mortgages"`
	Pension       []numeric.Decimal `json:"pension"`
	LifeInsurance []numeric.Decimal `json:"life_insurance"`
	LongTermCare  []numeric.Decimal `json:"long_term_care"`
	Investment    []numeric.Decimal `json:"investment"`
}

func (d *TaxDeductions) Rules() validation.Rules {
	amounts := func() []validation.Rule { return []validation.Rule{rule.Max(20), rule.Each(rule.Min(0))} }
	return validation.For(d,
		rule.Field(&d.Gifts, amounts()...),
		rule.Field(&d.Mortgages, rule.Max(20)),
		rule.Field(&d.Pension, amounts()...),
		rule.Field(&d.LifeInsurance, amounts()...),
		rule.Field(&d.LongTermCare, amounts()...),
		rule.Field(&d.Investment, amounts()...),
	)
}

func EmptyTaxDeductions() TaxDeductions {
	return TaxDeductions{
		Gifts: []numeric.Decimal{}, Mortgages: []TaxMortgage{}, Pension: []numeric.Decimal{},
		LifeInsurance: []numeric.Decimal{}, LongTermCare: []numeric.Decimal{}, Investment: []numeric.Decimal{},
	}
}

type TaxChild struct {
	Months      int  `json:"months"`
	Handicapped bool `json:"handicapped"`
}

func (c *TaxChild) Rules() validation.Rules {
	return validation.For(c, rule.Field(&c.Months, rule.Between(0, 12)))
}

type TaxYear struct {
	model.Model

	ID                       int64                  `json:"-"`
	AccountID                int64                  `json:"-"`
	Year                     int                    `json:"year"`
	ReducedSocialInsurance   bool                   `json:"reduced_social_insurance"`
	VoluntarySocialInsurance bool                   `json:"voluntary_social_insurance"`
	EmploymentSocialBase     numeric.Decimal        `json:"employment_social_base"`
	EETOff                   bool                   `json:"eet_off"`
	Advances                 db.JSON[[]TaxAdvance]  `json:"advances"`
	Deductions               db.JSON[TaxDeductions] `json:"deductions"`
	ApplyBasicDiscount       bool                   `json:"apply_basic_discount"`
	SpouseMonths             int                    `json:"spouse_months"`
	SpouseHandicappedMonths  int                    `json:"spouse_handicapped_months"`
	Children                 db.JSON[[]TaxChild]    `json:"children"`
	CreatedAt                time.Time              `json:"-"`
	UpdatedAt                time.Time              `json:"-"`
}

type IncomeTaxRecords struct {
	Settings TaxSettings
	Year     TaxYear
}

type TaxYearConstants struct {
	MinSocial            numeric.Decimal   `json:"min_social"`
	MinSocialBase        numeric.Decimal   `json:"min_social_base"`
	MinReducedSocial     *numeric.Decimal  `json:"min_reduced_social"`
	MinReducedSocialBase *numeric.Decimal  `json:"min_reduced_social_base"`
	MinHealth            numeric.Decimal   `json:"min_health"`
	BasicDiscount        numeric.Decimal   `json:"basic_discount"`
	SpouseDiscount       numeric.Decimal   `json:"spouse_discount"`
	SpouseIncomeLimit    numeric.Decimal   `json:"spouse_income_limit"`
	ChildBenefits        []numeric.Decimal `json:"child_benefits"`
	MortgageCap          numeric.Decimal   `json:"mortgage_cap"`
	MortgageCapAfter2021 numeric.Decimal   `json:"mortgage_cap_after_2021"`
	SavingsCap           numeric.Decimal   `json:"savings_cap"`
}

type SocialPrefill struct {
	FromMonth int             `json:"from_month"`
	Normal    numeric.Decimal `json:"normal"`
	Reduced   numeric.Decimal `json:"reduced"`
}

type IncomeTaxSchedule struct {
	Constants     TaxYearConstants
	SocialPrefill []SocialPrefill
}

type IncomeTaxDetails struct {
	SideActivity    bool
	AppliedFlatRate int
}
