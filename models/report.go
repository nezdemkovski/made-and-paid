package models

import (
	"time"

	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type ReportBasis string

const (
	ReportIssued   ReportBasis = "issued"
	ReportTaxable  ReportBasis = "taxable"
	ReportPaid     ReportBasis = "paid"
	ReportCashflow ReportBasis = "cashflow"
)

var ReportBases = []ReportBasis{ReportIssued, ReportTaxable, ReportPaid, ReportCashflow}

type GoalBasis string

const (
	GoalIssued  GoalBasis = "issued"
	GoalTaxable GoalBasis = "taxable"
	GoalPaid    GoalBasis = "paid"
)

var GoalBases = []GoalBasis{GoalIssued, GoalTaxable, GoalPaid}

type ReportPeriod string

const (
	PeriodMonths   ReportPeriod = "months"
	PeriodQuarters ReportPeriod = "quarters"
	PeriodYears    ReportPeriod = "years"
)

var ReportPeriods = []ReportPeriod{PeriodMonths, PeriodQuarters, PeriodYears}

type ReportVat string

const (
	ReportWithoutVat ReportVat = "without_vat"
	ReportWithVat    ReportVat = "with_vat"
	ReportVatOnly    ReportVat = "vat_only"
)

var ReportVats = []ReportVat{ReportWithoutVat, ReportWithVat, ReportVatOnly}

type RankingKind string

const (
	RankingCustomers RankingKind = "customers"
	RankingDebtors   RankingKind = "debtors"
	RankingSuppliers RankingKind = "suppliers"
	RankingCreditors RankingKind = "creditors"
)

var RankingKinds = []RankingKind{RankingCustomers, RankingDebtors, RankingSuppliers, RankingCreditors}

type VatThresholdList string

const (
	ThresholdUnreviewed    VatThresholdList = "unreviewed"
	ThresholdTotalInvoices VatThresholdList = "total_invoices"
	ThresholdCurrentPeriod VatThresholdList = "current_period"
)

var VatThresholdLists = []VatThresholdList{ThresholdTotalInvoices, ThresholdCurrentPeriod, ThresholdUnreviewed}

type ReportSettings struct {
	BusinessStartYear *int `json:"business_start_year,omitempty"`
	model.Model

	ID                   int64           `json:"-"`
	AccountID            int64           `json:"-"`
	GoalBasis            GoalBasis       `json:"goal_basis"`
	VatTurnoverLimit     numeric.Decimal `json:"vat_turnover_limit"`
	VatTurnoverHardLimit numeric.Decimal `json:"vat_turnover_hard_limit"`
	CreatedAt            time.Time       `json:"-"`
	UpdatedAt            time.Time       `json:"-"`
}

func (ReportSettings) TableName() string { return "report_settings" }

type Goal struct {
	model.Model

	ID        int64           `json:"-"`
	AccountID int64           `json:"-"`
	Year      int             `json:"year"`
	Month     int             `json:"month"`
	Incomes   numeric.Decimal `json:"incomes"`
	Expenses  numeric.Decimal `json:"expenses"`
	Note      *string         `json:"note"`
	CreatedAt time.Time       `json:"-"`
	UpdatedAt time.Time       `json:"-"`
}
