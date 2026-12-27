package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/support/apierr"
	"app/support/reportquery"
	"app/support/tax/decimal"
	"app/support/tax/reports"
)

const rankingPreview = 5

var errVatLimitsOrder = apierr.BadRequest("VAT_LIMITS_ORDER", "The second turnover limit must be higher than the first").On("vat_turnover_hard_limit")

type ReportOptions struct {
	Basis models.ReportBasis
	Vat   models.ReportVat
}

type ReportRow struct {
	Key          string           `json:"key"`
	Income       numeric.Decimal  `json:"income"`
	Expenses     numeric.Decimal  `json:"expenses"`
	Result       numeric.Decimal  `json:"result"`
	PrevIncome   numeric.Decimal  `json:"prev_income"`
	PrevExpenses numeric.Decimal  `json:"prev_expenses"`
	PrevResult   numeric.Decimal  `json:"prev_result"`
	IncomeYoy    *numeric.Decimal `json:"income_yoy"`
	ExpensesYoy  *numeric.Decimal `json:"expenses_yoy"`
	ResultYoy    *numeric.Decimal `json:"result_yoy"`
}

type Turnover struct {
	AdjustmentAvailable bool                `json:"adjustment_available"`
	Adjustment          *TurnoverAdjustment `json:"adjustment,omitempty"`
	Confirmed           numeric.Decimal     `json:"confirmed"`
	Provisional         numeric.Decimal     `json:"provisional"`
	Unreviewed          numeric.Decimal     `json:"unreviewed"`
	UnreviewedCount     int                 `json:"unreviewed_count"`
	Amount              numeric.Decimal     `json:"amount"`
	Exceeded            bool                `json:"exceeded"`
	Share               numeric.Decimal     `json:"share"`
	Total               numeric.Decimal     `json:"total"`
	ReverseCharge       numeric.Decimal     `json:"reverse_charge"`
	Abroad              numeric.Decimal     `json:"abroad"`
	Limit               numeric.Decimal     `json:"limit"`
	HardLimit           numeric.Decimal     `json:"hard_limit"`
}

type YearReport struct {
	Year     int                 `json:"year"`
	Period   models.ReportPeriod `json:"period"`
	Basis    models.ReportBasis  `json:"basis"`
	Vat      models.ReportVat    `json:"vat"`
	VatPayer bool                `json:"vat_payer"`
	Rows     []ReportRow         `json:"rows"`
	Headline PeriodTotals        `json:"headline"`
	Totals   ReportRow           `json:"totals"`
	Turnover *Turnover           `json:"turnover,omitempty"`
}

func (r YearReport) Filters() ReportFilters {
	return ReportFilters{Year: r.Year, Period: r.Period, Basis: r.Basis, Vat: r.Vat}
}

type PeriodTotals struct {
	Income   numeric.Decimal `json:"income"`
	Expenses numeric.Decimal `json:"expenses"`
	Result   numeric.Decimal `json:"result"`
}

type TagSum struct {
	TagID        *int64          `json:"tag_id"`
	Name         *string         `json:"name"`
	Color        *string         `json:"color"`
	Income       numeric.Decimal `json:"income"`
	Expenses     numeric.Decimal `json:"expenses"`
	IncomeShare  numeric.Decimal `json:"income_share"`
	ExpenseShare numeric.Decimal `json:"expense_share"`
}

type PeriodHistoryRow struct {
	Year int    `json:"year"`
	Key  string `json:"key"`
	PeriodTotals
}

type PeriodReport struct {
	Year    int                 `json:"year"`
	Period  models.ReportPeriod `json:"period"`
	No      int                 `json:"no"`
	Key     string              `json:"key"`
	From    string              `json:"from"`
	To      string              `json:"to"`
	Basis   models.ReportBasis  `json:"basis"`
	Vat     models.ReportVat    `json:"vat"`
	Totals  PeriodTotals        `json:"totals"`
	Tags    []TagSum            `json:"tags"`
	History []PeriodHistoryRow  `json:"history"`
}

type RankingRow struct {
	ContactID *int64          `json:"contact_id"`
	Name      string          `json:"name"`
	Amount    numeric.Decimal `json:"amount"`
	Count     int             `json:"count"`
}

type Rankings struct {
	Year      int          `json:"year"`
	Customers []RankingRow `json:"customers"`
	Debtors   []RankingRow `json:"debtors"`
	Suppliers []RankingRow `json:"suppliers"`
	Creditors []RankingRow `json:"creditors"`
}

type Ranking struct {
	Year int                `json:"year"`
	Kind models.RankingKind `json:"kind"`
	Only bool               `json:"only"`
	Rows []RankingRow       `json:"rows"`
}

type VatThresholdInvoices struct {
	AdjustmentAvailable bool                                          `json:"adjustment_available"`
	Adjustment          *TurnoverAdjustment                           `json:"adjustment,omitempty"`
	Year                int                                           `json:"year"`
	List                models.VatThresholdList                       `json:"list"`
	Invoices            *pagination.Paginator[models.InvoiceListItem] `json:"invoices"`
	Total               numeric.Decimal                               `json:"total"`
}

type GoalMonth struct {
	Month          int             `json:"month"`
	Incomes        numeric.Decimal `json:"incomes"`
	Expenses       numeric.Decimal `json:"expenses"`
	Note           *string         `json:"note"`
	ActualIncome   numeric.Decimal `json:"actual_income"`
	ActualExpenses numeric.Decimal `json:"actual_expenses"`
}

type GoalRow struct {
	Plan       numeric.Decimal  `json:"plan"`
	Actual     numeric.Decimal  `json:"actual"`
	Difference numeric.Decimal  `json:"difference"`
	Fulfilment *numeric.Decimal `json:"fulfilment"`
	Behind     bool             `json:"behind"`
}

type GoalSeries struct {
	Months []GoalRow `json:"months"`
	Total  GoalRow   `json:"total"`
}

type GoalsReport struct {
	Year    int              `json:"year"`
	Basis   models.GoalBasis `json:"basis"`
	Planned bool             `json:"planned"`
	Months  []GoalMonth      `json:"months"`
	Series  struct {
		Invoices GoalSeries `json:"invoices"`
		Expenses GoalSeries `json:"expenses"`
		Profits  GoalSeries `json:"profits"`
	} `json:"series"`
}

type GoalPlan struct {
	Month    int             `json:"month"`
	Incomes  numeric.Decimal `json:"incomes"`
	Expenses numeric.Decimal `json:"expenses"`
}

type GoalPlanForm struct {
	Month    int             `json:"month"`
	Incomes  numeric.Decimal `json:"incomes"`
	Expenses numeric.Decimal `json:"expenses"`
	Note     *string         `json:"note"`
}

type GoalsForm struct {
	Basis  models.GoalBasis `json:"basis"`
	Months []GoalPlanForm   `json:"months"`
}

func (f *GoalsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Basis, rule.Required, rule.In(models.GoalBases...)),
		rule.Field(&f.Months, rule.Max(12), rule.Func(distinctMonths)),
	)
}

func distinctMonths(_ context.Context, field validation.Field) error {
	bound, _ := field.Bound()
	plans, _ := bound.([]GoalPlanForm)
	seen := map[int]bool{}
	for _, plan := range plans {
		if plan.Month != 0 && seen[plan.Month] {
			return field.Fail("The :attribute field has a duplicate value.")
		}
		seen[plan.Month] = true
	}
	return nil
}

func (m *GoalPlanForm) Rules() validation.Rules {
	return validation.For(m,
		rule.Field(&m.Month, rule.Required, rule.Between(1, 12)),
		rule.Field(&m.Incomes, rule.Min(0)),
		rule.Field(&m.Expenses, rule.Min(0)),
	)
}

type ReportSettingsForm struct {
	BusinessStartYear    validation.Sometimes[*int]             `json:"business_start_year,omitzero"`
	GoalBasis            validation.Sometimes[models.GoalBasis] `json:"goal_basis,omitzero"`
	VatTurnoverLimit     validation.Sometimes[numeric.Decimal]  `json:"vat_turnover_limit,omitzero"`
	VatTurnoverHardLimit validation.Sometimes[numeric.Decimal]  `json:"vat_turnover_hard_limit,omitzero"`
}

func (f *ReportSettingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BusinessStartYear, rule.Between(1800, models.MaxYear)),
		rule.Field(&f.GoalBasis, rule.Required, rule.In(models.GoalBases...)),
		rule.Field(&f.VatTurnoverLimit, rule.Required, rule.Min(0)),
		rule.Field(&f.VatTurnoverHardLimit, rule.Required, rule.Min(0)),
	)
}

func ReportSettingsOf(ctx context.Context, accountID int64) (models.ReportSettings, error) {
	row, _, err := model.FirstOrCreate[models.ReportSettings](ctx, db.Values{"account_id": accountID}, nil)
	return row, err
}

func reportPreferences(ctx context.Context, accountID int64) (models.ReportSettings, error) {
	settings, err := model.Query[models.ReportSettings]().WhereEq("account_id", accountID).First(ctx)
	if db.IsNotFound(err) {
		return models.ReportSettings{
			AccountID: accountID, GoalBasis: models.GoalIssued,
			VatTurnoverLimit: numeric.MustParse("2000000.00"), VatTurnoverHardLimit: numeric.MustParse("2536500.00"),
		}, nil
	}
	return settings, err
}

func UpdateReportSettings(ctx context.Context, accountID int64, f ReportSettingsForm) error {
	if f.BusinessStartYear.Present && !SupportsAnnualTurnover(ctx) {
		return ErrCountryUnsupported
	}
	stored, err := ReportSettingsOf(ctx, accountID)
	if err != nil {
		return err
	}
	if !CurrentCapabilities(ctx).VATThreshold && (f.VatTurnoverLimit.Present || f.VatTurnoverHardLimit.Present) {
		return ErrCountryUnsupported
	}
	limit, hardLimit := orStored(f.VatTurnoverLimit, stored.VatTurnoverLimit), orStored(f.VatTurnoverHardLimit, stored.VatTurnoverHardLimit)
	if hardLimit.Cmp(limit) < 0 {
		return errVatLimitsOrder
	}
	_, err = model.Query[models.ReportSettings]().WhereEq("account_id", accountID).Update(ctx, db.Values{
		"business_start_year": f.BusinessStartYear, "goal_basis": f.GoalBasis, "vat_turnover_limit": f.VatTurnoverLimit, "vat_turnover_hard_limit": f.VatTurnoverHardLimit,
	})
	return err
}

const firstReportYear = 2009

func ReportYearsOf(ctx context.Context) []int {
	last := models.Today(ctx).Year + 1
	out := make([]int, 0, last-firstReportYear+1)
	for y := firstReportYear; y <= last; y++ {
		out = append(out, y)
	}
	return out
}

func DefaultReportVat(ctx context.Context, accountID int64) (models.ReportVat, error) {
	c, err := CompanyOf(ctx, accountID)
	if err != nil {
		return "", err
	}
	return reportVatOf(c), nil
}

func reportVatOf(c models.Company) models.ReportVat {
	if c.VatPayer() {
		return models.ReportWithoutVat
	}
	return models.ReportWithVat
}

func ReportOptionsOf(ctx context.Context, accountID int64, basis models.ReportBasis, vat models.ReportVat) (ReportOptions, error) {
	if basis == "" {
		basis = models.ReportIssued
	}
	if vat == "" {
		v, err := DefaultReportVat(ctx, accountID)
		if err != nil {
			return ReportOptions{}, err
		}
		vat = v
	}
	return ReportOptions{Basis: basis, Vat: vat}, nil
}
func fromMoney(m decimal.Money) numeric.Decimal { return m.Numeric() }

func fromMoneyPtr(m *decimal.Money) *numeric.Decimal { return decimal.NumericOf(m) }

func toMoney(d numeric.Decimal) decimal.Money { return decimal.FromNumeric(d) }

func reportRow(r reports.Row) ReportRow {
	return ReportRow{
		Key: r.Key, Income: fromMoney(r.Income), Expenses: fromMoney(r.Expenses), Result: fromMoney(r.Result),
		PrevIncome: fromMoney(r.PrevIncome), PrevExpenses: fromMoney(r.PrevExpenses), PrevResult: fromMoney(r.PrevResult),
		IncomeYoy: fromMoneyPtr(r.IncomeYoy), ExpensesYoy: fromMoneyPtr(r.ExpensesYoy), ResultYoy: fromMoneyPtr(r.ResultYoy),
	}
}

func periodTotals(t reports.Totals) PeriodTotals {
	return PeriodTotals{Income: fromMoney(t.Income), Expenses: fromMoney(t.Expenses), Result: fromMoney(t.Result)}
}

func YearReportOf(ctx context.Context, accountID int64, f ReportFilters) (YearReport, error) {
	company, err := CompanyOf(ctx, accountID)
	if err != nil {
		return YearReport{}, err
	}
	f = f.resolvedFor(ctx, company)
	year, period, opts := f.Year, f.Period, f.Options()
	ledger, err := ledgerOf(ctx, accountID, opts, reportquery.Scope{Span: reports.YearWindow(year, reports.Period(period)), Group: reportquery.Monthly})
	if err != nil {
		return YearReport{}, err
	}
	var turnover *Turnover
	if CapabilitiesFor(company.Country).VATThreshold {
		thresholds, err := turnoverOf(ctx, accountID, company, year)
		if err != nil {
			return YearReport{}, err
		}
		turnover = &thresholds
	}
	table := reports.Year(reports.YearOptions{Ledger: ledger, Year: year, Period: reports.Period(period)})
	out := YearReport{
		Year: year, Period: period, Basis: opts.Basis, Vat: opts.Vat, VatPayer: company.VatPayer(),
		Rows: make([]ReportRow, 0, len(table.Rows)), Headline: periodTotals(table.Headline), Totals: reportRow(table.Totals), Turnover: turnover,
	}
	for _, r := range table.Rows {
		out.Rows = append(out.Rows, reportRow(r))
	}
	return out, nil
}

func CurrentPeriodNo(ctx context.Context, period models.ReportPeriod) int {
	return reports.CurrentPeriodNo(models.Today(ctx).Month, reports.Period(period))
}

func PeriodReportOf(ctx context.Context, accountID int64, year int, period models.ReportPeriod, no int, opts ReportOptions) (PeriodReport, error) {
	ledger, err := ledgerOf(ctx, accountID, opts, reportquery.Scope{Span: reports.PeriodWindow(year, reports.Period(period), no)})
	if err != nil {
		return PeriodReport{}, err
	}
	s := reports.PeriodReport(reports.PeriodOptions{Ledger: ledger, Year: year, Period: reports.Period(period), No: no})
	out := PeriodReport{
		Year: year, Period: period, No: s.No, Key: s.Key, From: s.From, To: s.To, Basis: opts.Basis, Vat: opts.Vat,
		Totals: periodTotals(s.Totals), Tags: make([]TagSum, 0, len(s.Tags)), History: make([]PeriodHistoryRow, 0, len(s.History)),
	}
	if out.Tags, err = namedTagSums(ctx, accountID, s.Tags); err != nil {
		return PeriodReport{}, err
	}
	for _, h := range s.History {
		out.History = append(out.History, PeriodHistoryRow{Year: h.Year, Key: h.Key, PeriodTotals: periodTotals(h.Totals)})
	}
	return out, nil
}

type ReportFilters struct {
	Year   int                 `json:"year,omitempty"`
	Period models.ReportPeriod `json:"period,omitempty"`
	Basis  models.ReportBasis  `json:"basis,omitempty"`
	Vat    models.ReportVat    `json:"vat,omitempty"`
}

func (f *ReportFilters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Year, rule.When(f.Year != 0, rule.Between(models.MinYear, models.MaxYear))),
		rule.Field(&f.Period, rule.In(models.ReportPeriods...)),
		rule.Field(&f.Basis, rule.In(models.ReportBases...)),
		rule.Field(&f.Vat, rule.In(models.ReportVats...)),
	)
}

func (f ReportFilters) Resolved(ctx context.Context, accountID int64) (ReportFilters, error) {
	var company models.Company
	if f.Vat == "" {
		c, err := CompanyOf(ctx, accountID)
		if err != nil {
			return ReportFilters{}, err
		}
		company = c
	}
	return f.resolvedFor(ctx, company), nil
}

func (f ReportFilters) resolvedFor(ctx context.Context, company models.Company) ReportFilters {
	if f.Year == 0 {
		f.Year = models.Today(ctx).Year
	}
	if f.Period == "" {
		f.Period = models.PeriodMonths
	}
	if f.Basis == "" {
		f.Basis = models.ReportIssued
	}
	if f.Vat == "" {
		f.Vat = reportVatOf(company)
	}
	return f
}

func (f ReportFilters) Options() ReportOptions { return ReportOptions{Basis: f.Basis, Vat: f.Vat} }
