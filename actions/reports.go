package actions

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/support/apierr"
	"app/support/money"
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
	Amount        numeric.Decimal `json:"amount"`
	Exceeded      bool            `json:"exceeded"`
	Share         numeric.Decimal `json:"share"`
	Total         numeric.Decimal `json:"total"`
	ReverseCharge numeric.Decimal `json:"reverse_charge"`
	Abroad        numeric.Decimal `json:"abroad"`
	Limit         numeric.Decimal `json:"limit"`
	HardLimit     numeric.Decimal `json:"hard_limit"`
}

type YearReport struct {
	Year     int                 `json:"year"`
	Period   models.ReportPeriod `json:"period"`
	Basis    models.ReportBasis  `json:"basis"`
	Vat      models.ReportVat    `json:"vat"`
	VatPayer bool                `json:"vat_payer"`
	Rows     []ReportRow         `json:"rows"`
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
	Year     int                                           `json:"year"`
	List     models.VatThresholdList                       `json:"list"`
	Invoices *pagination.Paginator[models.InvoiceListItem] `json:"invoices"`
	Total    numeric.Decimal                               `json:"total"`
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
		rule.Field(&f.Months, rule.Max(12)),
	)
}

func (m *GoalPlanForm) Rules() validation.Rules {
	return validation.For(m,
		rule.Field(&m.Month, rule.Required, rule.Between(1, 12)),
		rule.Field(&m.Incomes, rule.Min(0)),
		rule.Field(&m.Expenses, rule.Min(0)),
	)
}

type ReportSettingsForm struct {
	GoalBasis            validation.Sometimes[models.GoalBasis] `json:"goal_basis,omitzero"`
	VatTurnoverLimit     validation.Sometimes[numeric.Decimal]  `json:"vat_turnover_limit,omitzero"`
	VatTurnoverHardLimit validation.Sometimes[numeric.Decimal]  `json:"vat_turnover_hard_limit,omitzero"`
}

func (f *ReportSettingsForm) Rules() validation.Rules {
	return validation.For(f,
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
			VatTurnoverLimit: numeric.MustParse("2000000.00"), VatTurnoverHardLimit: numeric.MustParse("2536000.00"),
		}, nil
	}
	return settings, err
}

func UpdateReportSettings(ctx context.Context, accountID int64, f ReportSettingsForm) error {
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
		"goal_basis": f.GoalBasis, "vat_turnover_limit": f.VatTurnoverLimit, "vat_turnover_hard_limit": f.VatTurnoverHardLimit,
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

type entryRow struct {
	ID               int64                    `db:"id"`
	TagID            *int64                   `db:"tag_id"`
	ContactID        *int64                   `db:"contact_id"`
	Party            string                   `db:"party"`
	Date             string                   `db:"date"`
	Amount           string                   `db:"amount"`
	Previous         string                   `db:"previous"`
	DocumentVAT      string                   `db:"document_vat"`
	DocumentTotal    *string                  `db:"document_total"`
	SelfAssessedCost *string                  `db:"self_assessed_cost"`
	AfterAdvances    *db.JSON[[]vatAmountRow] `db:"after_advances"`
}

func reportCurrency(ctx context.Context) currency.Code {
	return currency.Code(CountryCurrency(currentCountry(ctx)))
}

func (e entryRow) entry(kind reports.EntryKind, unit currency.Code) reports.Entry {
	out := reports.Entry{Kind: kind, ID: int(e.ID), Date: e.Date, Amount: decimal.NewMoney(decimal.MustParse(e.Amount)).In(unit), Party: e.Party, Name: e.Party}
	if e.ContactID != nil {
		id := int(*e.ContactID)
		out.SubjectID = &id
	}
	if e.TagID != nil {
		id := int(*e.TagID)
		out.TagID = &id
	}
	return out
}

func (e entryRow) paymentVAT(unit currency.Code) decimal.Money {
	if e.AfterAdvances == nil || len(e.AfterAdvances.V) == 0 {
		return decimal.NewMoney(decimal.MustParse(e.DocumentVAT))
	}
	amounts := make([]decimal.Money, len(e.AfterAdvances.V))
	for i, r := range e.AfterAdvances.V {
		amounts[i] = r.Vat.In(unit)
	}
	return reports.Sum(amounts)
}

func (e entryRow) selfAssessedCost(payment decimal.Money) decimal.Money {
	extra := payment
	extra.Amount = decimal.Zero()
	if e.SelfAssessedCost != nil && e.DocumentTotal != nil {
		extra.Amount = decimal.Proportion(decimal.Share{
			Amount: decimal.MustParse(*e.SelfAssessedCost), Part: payment.Amount, Total: decimal.MustParse(*e.DocumentTotal),
		})
	}
	return extra
}

func byPayments(basis models.ReportBasis) bool {
	return basis == models.ReportPaid || basis == models.ReportCashflow
}

func placeholders(n int) string { return strings.TrimSuffix(strings.Repeat("?, ", n), ", ") }

func entryVat(opts ReportOptions) models.ReportVat {
	if opts.Basis == models.ReportCashflow {
		return models.ReportWithVat
	}
	return opts.Vat
}

var (
	invoiceAmounts = map[models.ReportVat]string{
		models.ReportWithoutVat: "(i.total_local - i.vat_total_local)",
		models.ReportWithVat:    "i.total_local",
		models.ReportVatOnly:    "i.vat_total_local",
	}

	invoiceVatAfterAdvances = `(case when jsonb_array_length(coalesce(i.vat_rows_after_advances, '[]'::jsonb)) = 0 then i.vat_total_local
		else (select sum((r->>'vat_local')::numeric) from jsonb_array_elements(i.vat_rows_after_advances) r) end)`

	expenseAmounts = map[models.ReportVat]string{
		models.ReportWithoutVat: "(case when e.transferred_tax_liability then e.total_local else e.total_local - e.vat_total_local end)",
		models.ReportWithVat:    "e.total_local",
		models.ReportVatOnly:    "e.vat_total_local",
		withoutDeductibleVat:    "(e.total_local + " + selfAssessedExpenseVat + " - " + deductibleExpenseVat + ")",
	}
)

const (
	withoutDeductibleVat   models.ReportVat = "without_deductible_vat"
	deductibleExpenseVat                    = "(case when e.vat_payer then round(e.vat_total_local * coalesce(e.vat_deduction_percent, 100) / 100, 2) else 0 end)"
	selfAssessedExpenseVat                  = "(case when e.transferred_tax_liability then e.vat_total_local else 0 end)"
)

const (
	firstInvoiceTag = "(select dt.tag_id from invoice_tag dt where dt.invoice_id = i.id order by dt.position, dt.tag_id limit 1)"
	firstExpenseTag = "(select dt.tag_id from expense_tag dt where dt.expense_id = e.id order by dt.position, dt.tag_id limit 1)"
	invoiceHasTag   = "exists (select 1 from invoice_tag dt where dt.invoice_id = i.id and dt.tag_id = ?)"
	expenseHasTag   = "exists (select 1 from expense_tag dt where dt.expense_id = e.id and dt.tag_id = ?)"
)

type ledgerGrouping int

const (
	individualEntries ledgerGrouping = iota
	dailyTotals
	monthlyTotals
)

func (group ledgerGrouping) date(column string) string {
	if group == monthlyTotals {
		return "date_trunc('month', " + column + ")::date"
	}
	return column
}

type ledgerScope struct {
	Span   reports.Span
	Tagged *int64
	Group  ledgerGrouping
}

func tagColumn(first, has string, tagged *int64) (string, []any) {
	if tagged == nil {
		return first + " as tag_id", nil
	}
	return "case when " + has + " then ?::bigint else " + first + " end as tag_id", []any{*tagged, *tagged}
}

func documentDate(alias string, basis models.ReportBasis) string {
	if basis == models.ReportTaxable {
		return "coalesce(" + alias + ".taxable_fulfillment_due, " + alias + ".issued_on)"
	}
	return alias + ".issued_on"
}

var issuedIncomeTypes = []models.DocumentType{models.DocumentTypeInvoice, models.DocumentTypeCorrection}

func incomeEntries(ctx context.Context, accountID int64, opts ReportOptions, scope ledgerScope) ([]reports.Entry, error) {
	vat := entryVat(opts)
	types := slices.Clone(issuedIncomeTypes)
	q := db.Table("invoices as i").WhereEq("i.account_id", accountID).WhereRaw(liveInvoice).WhereNe("i.status", models.InvoiceCancelled)
	amount := invoiceAmounts[vat]
	if byPayments(opts.Basis) {
		types = append(types, models.DocumentTypeProforma)
	} else if vat == models.ReportVatOnly {
		types, amount = append(types, models.DocumentTypeTaxDocument), invoiceVatAfterAdvances
	}
	q = q.WhereIn("i.document_type", types)
	if scope.Group == individualEntries {
		tag, args := tagColumn(firstInvoiceTag, invoiceHasTag, scope.Tagged)
		q = q.Select("i.id", "i.contact_id").SelectRaw("i.client->>'name' as party").SelectRaw(tag, args...)
	}
	if byPayments(opts.Basis) {
		return paymentEntries(ctx, q, scope, vat, reports.EntryInvoice)
	}
	on := documentDate("i", opts.Basis)
	q = q.WhereRaw(on+" between ? and ?", scope.Span.From, scope.Span.To)
	if scope.Group != individualEntries {
		return groupedEntries(ctx, reports.EntryInvoice, q, scope.Group.date(on), amount)
	}
	return entriesOf(ctx, reports.EntryInvoice, q.OrderBy("i.id").SelectRaw(on+"::text as date, "+amount+"::text as amount"))
}

func expenseEntries(ctx context.Context, accountID int64, opts ReportOptions, scope ledgerScope) ([]reports.Entry, error) {
	vat := entryVat(opts)
	q := db.Table("expenses as e").WhereEq("e.account_id", accountID).WhereRaw(liveExpense)
	if opts.Basis != models.ReportCashflow {
		q = q.WhereEq("e.tax_deductible", true)
	}
	if scope.Group == individualEntries {
		tag, args := tagColumn(firstExpenseTag, expenseHasTag, scope.Tagged)
		q = q.Select("e.id", "e.contact_id").SelectRaw("coalesce(e.supplier->>'name', '') as party").SelectRaw(tag, args...)
	}
	if byPayments(opts.Basis) {
		return paymentEntries(ctx, q, scope, vat, reports.EntryExpense)
	}
	on := documentDate("e", opts.Basis)
	q = q.WhereRaw(on+" between ? and ?", scope.Span.From, scope.Span.To)
	if scope.Group != individualEntries {
		return groupedEntries(ctx, reports.EntryExpense, q, scope.Group.date(on), expenseAmounts[vat])
	}
	return entriesOf(ctx, reports.EntryExpense, q.OrderBy("e.id").SelectRaw(on+"::text as date, "+expenseAmounts[vat]+"::text as amount"))
}

func paymentEntries(ctx context.Context, q *db.Query, scope ledgerScope, vat models.ReportVat, kind reports.EntryKind) ([]reports.Entry, error) {
	k, alias := invoicePaymentKind, "i"
	if kind == reports.EntryExpense {
		k, alias = expensePaymentKind, "e"
	}
	q = q.Join(k.payments+" as p", "p."+k.documentID, "=", alias+".id")
	if vat == models.ReportWithVat {
		q = q.WhereBetween("p.paid_on", scope.Span.From, scope.Span.To)
		const gross = "coalesce(p.local_amount,p.amount)"
		if scope.Group != individualEntries {
			return groupedEntries(ctx, kind, q, scope.Group.date("p.paid_on"), gross)
		}
		return entriesOf(ctx, kind, q.SelectRaw("p.paid_on::text as date, "+gross+"::text as amount").OrderBy("p.paid_on").OrderBy("p.id"))
	}
	previous := `coalesce(sum(coalesce(p.local_amount, p.amount)) over (
		partition by p.` + k.documentID + ` order by p.paid_on, p.id
		rows between unbounded preceding and 1 preceding), 0)`
	documentVAT := "case when e.transferred_tax_liability then 0 else e.vat_total_local end"
	if vat == withoutDeductibleVat {
		documentVAT = "case when e.transferred_tax_liability then 0 else " + deductibleExpenseVat + " end"
		q = q.SelectRaw("e.total_local::text as document_total, (" + selfAssessedExpenseVat + " - case when e.transferred_tax_liability then " + deductibleExpenseVat + " else 0 end)::text as self_assessed_cost")
	}
	if kind == reports.EntryInvoice {
		q = q.LeftJoin("invoices as tax_document", "tax_document.id", "=", "p.tax_document_id")
		previous = "case when tax_document.id is null then " + previous + " else 0 end"
		documentVAT = "coalesce(tax_document.vat_total_local, i.vat_total_local)"
		q = q.SelectRaw("case when p.tax_document_id is null then i.vat_rows_after_advances end as after_advances")
	}
	payments := q.WhereLe("p.paid_on", scope.Span.To).Select("p.paid_on").
		SelectRaw("p.id as payment_id, coalesce(p.local_amount, p.amount)::text as amount").
		SelectRaw(previous + "::text as previous, " + documentVAT + "::text as document_vat")
	q = db.TableSub(payments, "payments").WhereGe("paid_on", scope.Span.From).
		SelectRaw(scope.Group.date("paid_on")+"::text as date").Select("amount", "previous", "document_vat")
	if kind == reports.EntryInvoice {
		q = q.Select("after_advances")
	}
	if vat == withoutDeductibleVat {
		q = q.Select("document_total", "self_assessed_cost")
	}
	if scope.Group == individualEntries {
		q = q.Select("id", "tag_id", "contact_id", "party")
	}
	entries := []reports.Entry{}
	unit := reportCurrency(ctx)
	rows := q.OrderBy("paid_on").OrderBy("payment_id").Cursor[entryRow](ctx)
	for row, err := range rows {
		if err != nil {
			return nil, err
		}
		entry := row.entry(kind, unit)
		split := reports.SplitLocalPayment(reports.LocalPaymentInput{
			Amount:      entry.Amount,
			Previous:    decimal.NewMoney(decimal.MustParse(row.Previous)),
			DocumentVAT: row.paymentVAT(unit),
		})
		entry.Amount = split.Net.Plus(row.selfAssessedCost(entry.Amount))
		if vat == models.ReportVatOnly {
			entry.Amount = split.VAT
		}
		if scope.Group != individualEntries {
			entries = reports.AppendByDateOwned(entries, entry)
		} else {
			entries = append(entries, entry)
		}
	}
	return entries, nil
}

func groupedEntries(ctx context.Context, kind reports.EntryKind, q *db.Query, on, amount string) ([]reports.Entry, error) {
	return entriesOf(ctx, kind, q.SelectRaw("("+on+")::text as date, sum("+amount+")::text as amount").
		GroupBy("date").OrderBy("date"))
}

func entriesOf(ctx context.Context, kind reports.EntryKind, q *db.Query) ([]reports.Entry, error) {
	rows, err := q.Get[entryRow](ctx)
	if err != nil {
		return nil, err
	}
	unit := reportCurrency(ctx)
	out := make([]reports.Entry, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.entry(kind, unit))
	}
	return out, nil
}

func ledgerOf(ctx context.Context, accountID int64, opts ReportOptions, scope ledgerScope) (reports.Ledger, error) {
	income, err := incomeEntries(ctx, accountID, opts, scope)
	if err != nil {
		return reports.Ledger{}, err
	}
	costs, err := expenseEntries(ctx, accountID, opts, scope)
	if err != nil {
		return reports.Ledger{}, err
	}
	return reports.Ledger{Income: income, Costs: costs}, nil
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
	ledger, err := ledgerOf(ctx, accountID, opts, ledgerScope{Span: reports.YearWindow(year, reports.Period(period)), Group: monthlyTotals})
	if err != nil {
		return YearReport{}, err
	}
	var turnover *Turnover
	if CapabilitiesFor(company.Country).VATThreshold {
		thresholds, err := turnoverOf(ctx, accountID, company, turnoverQuery(accountID, year))
		if err != nil {
			return YearReport{}, err
		}
		turnover = &thresholds
	}
	table := reports.Year(reports.YearOptions{Ledger: ledger, Year: year, Period: reports.Period(period)})
	out := YearReport{
		Year: year, Period: period, Basis: opts.Basis, Vat: opts.Vat, VatPayer: company.VatPayer(),
		Rows: make([]ReportRow, 0, len(table.Rows)), Totals: reportRow(table.Totals), Turnover: turnover,
	}
	for _, r := range table.Rows {
		out.Rows = append(out.Rows, reportRow(r))
	}
	return out, nil
}

func turnoverQuery(accountID int64, year int) *db.Query {
	span := reports.MonthlyWindow(year)
	return db.Table("invoices as i").WhereEq("i.account_id", accountID).WhereRaw(liveInvoice).
		WhereIn("i.document_type", []models.DocumentType{models.DocumentTypeInvoice, models.DocumentTypeCorrection}).
		WhereNe("i.status", models.InvoiceCancelled).
		WhereRaw(documentDate("i", models.ReportTaxable)+" between ? and ?", span.From, span.To)
}

func turnoverOf(ctx context.Context, accountID int64, company models.Company, q *db.Query) (Turnover, error) {
	settings, err := reportPreferences(ctx, accountID)
	if err != nil {
		return Turnover{}, err
	}
	rows, err := q.SelectRaw("sum(i.subtotal_local)::text as amount, i.transferred_tax_liability as reverse_charge").
		SelectRaw("coalesce(i.client->>'country', '') not in ('', ?) as abroad", company.Country).
		GroupBy("reverse_charge", "abroad").Get[struct {
		Amount        string `db:"amount"`
		ReverseCharge bool   `db:"reverse_charge"`
		Abroad        bool   `db:"abroad"`
	}](ctx)
	if err != nil {
		return Turnover{}, err
	}
	opts := reports.TurnoverOptions{Limit: toMoney(settings.VatTurnoverLimit)}
	for _, r := range rows {
		opts.Rows = append(opts.Rows, reports.TurnoverRow{
			Amount: decimal.NewMoney(decimal.MustParse(r.Amount)), ReverseCharge: r.ReverseCharge, Abroad: r.Abroad,
		})
	}
	t := reports.Turnover(opts)
	return Turnover{
		Amount: fromMoney(t.Amount), Exceeded: t.Exceeded, Share: fromMoney(t.Share), Total: fromMoney(t.Total),
		ReverseCharge: fromMoney(t.ReverseCharge), Abroad: fromMoney(t.Abroad),
		Limit: settings.VatTurnoverLimit, HardLimit: settings.VatTurnoverHardLimit,
	}, nil
}

func VatThresholdInvoicesOf(ctx context.Context, accountID int64, year int, list models.VatThresholdList, page pagination.Page) (VatThresholdInvoices, error) {
	company, err := CompanyOf(ctx, accountID)
	if err != nil {
		return VatThresholdInvoices{}, err
	}
	q := turnoverQuery(accountID, year)
	turnover, err := turnoverOf(ctx, accountID, company, q)
	if err != nil {
		return VatThresholdInvoices{}, err
	}
	out := VatThresholdInvoices{Year: year, List: list, Total: turnover.Amount}
	if list == models.ThresholdTotalInvoices {
		out.Total = turnover.Total
	} else {
		q = q.WhereEq("i.transferred_tax_liability", false)
	}
	invoices := model.Query[models.Invoice]().WhereEq("account_id", accountID).WhereIn("id", q.Select("i.id")).
		OrderByDesc("issued_on").OrderByDesc("id")
	out.Invoices, err = PaginateInvoices(ctx, invoices, page)
	if err != nil {
		return VatThresholdInvoices{}, err
	}
	return out, nil
}

func CurrentPeriodNo(ctx context.Context, period models.ReportPeriod) int {
	month := models.Today(ctx).Month
	switch period {
	case models.PeriodMonths:
		return int(month)
	case models.PeriodQuarters:
		return (int(month)-1)/3 + 1
	}
	return 1
}

func PeriodReportOf(ctx context.Context, accountID int64, year int, period models.ReportPeriod, no int, opts ReportOptions) (PeriodReport, error) {
	ledger, err := ledgerOf(ctx, accountID, opts, ledgerScope{Span: reports.PeriodWindow(year, reports.Period(period), no)})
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

func rankingRows(ctx context.Context, accountID int64, year int, kind models.RankingKind, only bool, limit int) ([]reports.RankRow, error) {
	unit := reportCurrency(ctx)
	var ranking reports.Ranking
	from, to := fmt.Sprintf("%d-01-01", year), fmt.Sprintf("%d-12-31", year)
	today := models.Today(ctx)
	switch kind {
	case models.RankingCustomers, models.RankingDebtors:
		customers := kind == models.RankingCustomers
		where := "i.account_id = ? and " + liveInvoice + " and i.status <> ? and i.issued_on between ? and ?"
		args := []any{accountID, models.InvoiceCancelled, from, to}
		var columns string
		switch {
		case customers && !only:
			columns = `, i.exchange_rate::text, (case when exists (select 1 from invoices p where p.id = i.proforma_id
				and p.account_id = i.account_id and p.proforma_followup = ?) then i.advances_total else 0 end)::text as advance`
			args = append([]any{models.FollowupFinalInvoice}, args...)
			where += " and (i.document_type in (?, ?) or (i.document_type = ? and i.proforma_followup = ?))"
			args = append(args, models.DocumentTypeInvoice, models.DocumentTypeCorrection, models.DocumentTypeProforma, models.FollowupFinalInvoice)
		case customers:
			where += " and i.document_type in (?, ?) and i.status = ?"
			args = append(args, models.DocumentTypeInvoice, models.DocumentTypeCorrection, models.InvoicePaid)
		default:
			columns = ", i.total::text, i.payable::text"
			where += " and i.document_type in (?, ?) and i.status in (?, ?) and i.payable <> 0"
			args = append(args, models.DocumentTypeInvoice, models.DocumentTypeCorrection, models.InvoiceOpen, models.InvoiceSent)
			if only {
				where += " and i.due_on < ?"
				args = append(args, today)
			}
		}
		invoices := db.Cursor[struct {
			ContactID  *int   `db:"contact_id"`
			Name       string `db:"name"`
			TotalLocal string `db:"total_local"`
			VATLocal   string `db:"vat_total_local"`
			Total      string `db:"total"`
			Payable    string `db:"payable"`
			Advance    string `db:"advance"`
			Rate       string `db:"exchange_rate"`
		}](ctx, fmt.Sprintf(`select i.contact_id, i.client->>'name' as name, i.total_local::text, i.vat_total_local::text%s
			from invoices i where %s order by i.id`, columns, where), args...)
		for i, err := range invoices {
			if err != nil {
				return nil, err
			}
			invoice := reports.RankingInvoice{Currency: unit, TotalLocal: decimal.MustParse(i.TotalLocal), VATLocal: decimal.MustParse(i.VATLocal)}
			var amount decimal.Money
			if customers {
				if !only {
					invoice.Advance = reports.Conversion{Amount: decimal.MustParse(i.Advance), Rate: decimal.MustParse(i.Rate)}
				}
				amount = invoice.Customer()
			} else {
				invoice.Total, invoice.Payable = decimal.MustParse(i.Total), decimal.MustParse(i.Payable)
				amount = invoice.Debtor()
			}
			ranking.Add(reports.Entry{SubjectID: i.ContactID, Name: i.Name, Amount: amount})
		}
		return ranking.Rows(limit), nil
	}
	suppliers := kind == models.RankingSuppliers
	where := "e.account_id = ? and " + liveExpense + " and e.issued_on between ? and ? and e.tax_deductible"
	args := []any{accountID, from, to}
	switch {
	case suppliers && only:
		where += " and e.status = ?"
		args = append(args, models.ExpensePaid)
	case !suppliers:
		where += " and e.status = ?"
		args = append(args, models.ExpenseOpen)
		if only {
			where += " and e.due_on < ?"
			args = append(args, today)
		}
	}

	expenses := db.Cursor[entryRow](ctx, fmt.Sprintf(`select e.contact_id, coalesce(e.supplier->>'name', '') as party,
		e.subtotal_local::text as amount from expenses e where %s order by e.id`, where), args...)
	for row, err := range expenses {
		if err != nil {
			return nil, err
		}
		ranking.Add(row.entry(reports.EntryExpense, unit))
	}
	return ranking.Rows(limit), nil
}

func RankingOf(ctx context.Context, accountID int64, year int, kind models.RankingKind, only bool, limit int) ([]RankingRow, error) {
	ranked, err := rankingRows(ctx, accountID, year, kind, only, limit)
	if err != nil {
		return nil, err
	}
	out := make([]RankingRow, 0, len(ranked))
	for _, r := range ranked {
		row := RankingRow{Name: r.Name, Amount: fromMoney(r.Amount), Count: r.Count}
		if r.SubjectID != nil {
			id := int64(*r.SubjectID)
			row.ContactID = &id
		}
		out = append(out, row)
	}
	return out, nil
}

func RankingsOf(ctx context.Context, accountID int64, year int, only map[models.RankingKind]bool) (Rankings, error) {
	out := Rankings{Year: year}
	targets := map[models.RankingKind]*[]RankingRow{
		models.RankingCustomers: &out.Customers, models.RankingDebtors: &out.Debtors,
		models.RankingSuppliers: &out.Suppliers, models.RankingCreditors: &out.Creditors,
	}
	for _, kind := range models.RankingKinds {
		rows, err := RankingOf(ctx, accountID, year, kind, only[kind], rankingPreview)
		if err != nil {
			return Rankings{}, err
		}
		*targets[kind] = rows
	}
	return out, nil
}

func percentOfWhole(p int) *num.Percentage {
	v := num.MakePercentage(int64(p), 2)
	return &v
}

func monthlyActuals(ctx context.Context, accountID int64, year int, basis models.GoalBasis, pct *[2]int) ([]reports.MonthSum, error) {
	opts, err := ReportOptionsOf(ctx, accountID, models.ReportBasis(basis), "")
	if err != nil {
		return nil, err
	}
	ledger, err := ledgerOf(ctx, accountID, opts, ledgerScope{Span: reports.MonthlyWindow(year), Group: monthlyTotals})
	if err != nil {
		return nil, err
	}
	monthly := reports.MonthlyOptions{Ledger: ledger, Year: year}
	if pct != nil {
		monthly.IncomePct, monthly.ExpensePct = percentOfWhole(pct[0]), percentOfWhole(pct[1])
	}
	return reports.Monthly(monthly).Months, nil
}

func goalRow(r reports.GoalRow) GoalRow {
	return GoalRow{Plan: fromMoney(r.Plan), Actual: fromMoney(r.Actual), Difference: fromMoney(r.Difference), Fulfilment: fromMoneyPtr(r.Fulfilment), Behind: r.Behind}
}

func goalSeries(s reports.GoalSeries) GoalSeries {
	out := GoalSeries{Months: make([]GoalRow, 0, len(s.Months)), Total: goalRow(s.Total)}
	for _, m := range s.Months {
		out.Months = append(out.Months, goalRow(m))
	}
	return out
}

func GoalsOf(ctx context.Context, accountID int64, year int) (GoalsReport, error) {
	settings, err := reportPreferences(ctx, accountID)
	if err != nil {
		return GoalsReport{}, err
	}
	rows, err := model.Query[models.Goal]().WhereEq("account_id", accountID).WhereEq("year", year).Get(ctx)
	if err != nil {
		return GoalsReport{}, err
	}
	actuals, err := monthlyActuals(ctx, accountID, year, settings.GoalBasis, nil)
	if err != nil {
		return GoalsReport{}, err
	}
	byMonth := map[int]models.Goal{}
	out := GoalsReport{Year: year, Basis: settings.GoalBasis, Months: make([]GoalMonth, 0, len(actuals))}
	for _, g := range rows {
		byMonth[g.Month] = g
		out.Planned = out.Planned || !g.Incomes.IsZero() || !g.Expenses.IsZero()
	}
	unit := reportCurrency(ctx)
	input := make([]reports.GoalMonth, 0, len(actuals))
	for _, a := range actuals {
		g, ok := byMonth[a.Month]
		if !ok {
			g = models.Goal{Incomes: numeric.FromInt(0), Expenses: numeric.FromInt(0)}
		}
		m := GoalMonth{Month: a.Month, Incomes: g.Incomes, Expenses: g.Expenses, Note: g.Note, ActualIncome: fromMoney(a.Income), ActualExpenses: fromMoney(a.Expenses)}
		out.Months = append(out.Months, m)
		input = append(input, reports.GoalMonth{Incomes: toMoney(m.Incomes).In(unit), Expenses: toMoney(m.Expenses).In(unit), ActualIncome: a.Income, ActualExpenses: a.Expenses})
	}
	series := reports.GoalsOf(input)
	out.Series.Invoices, out.Series.Expenses, out.Series.Profits = goalSeries(series.Invoices), goalSeries(series.Expenses), goalSeries(series.Profits)
	return out, nil
}

func SaveGoals(ctx context.Context, accountID int64, year int, f GoalsForm) error {
	if _, err := ReportSettingsOf(ctx, accountID); err != nil {
		return err
	}
	now := date.Now(ctx)
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.ReportSettings]().WhereEq("account_id", accountID).Update(ctx, db.Values{"goal_basis": f.Basis}); err != nil {
			return err
		}
		if _, err := model.Query[models.Goal]().WhereEq("account_id", accountID).WhereEq("year", year).Delete(ctx); err != nil {
			return err
		}
		rows := []db.Values{}
		unit := string(reportCurrency(ctx))
		for _, m := range f.Months {
			if !money.FitsCurrency(m.Incomes, unit) || !money.FitsCurrency(m.Expenses, unit) {
				return apierr.BadRequest("DOCUMENT_PRECISION_INVALID", "Use the number of decimal places supported by this currency.").On("months")
			}
			var note *string
			if m.Note != nil && strings.TrimSpace(*m.Note) != "" {
				trimmed := strings.TrimSpace(*m.Note)
				note = &trimmed
			}
			if m.Incomes.IsZero() && m.Expenses.IsZero() && note == nil {
				continue
			}
			rows = append(rows, db.Values{
				"account_id": accountID, "year": year, "month": m.Month, "incomes": money.WithPrecision(m.Incomes, unit), "expenses": money.WithPrecision(m.Expenses, unit),
				"note": note, "created_at": now, "updated_at": now,
			})
		}
		if len(rows) == 0 {
			return nil
		}
		_, err := db.Table("goals").Upsert(ctx, rows, []string{"account_id", "year", "month"}, []string{"incomes", "expenses", "note", "updated_at"})
		return err
	})
}

func GoalPlansOf(ctx context.Context, accountID int64, year int, basis models.GoalBasis, incomePct, expensePct int) ([]GoalPlan, error) {
	last, err := monthlyActuals(ctx, accountID, year-1, basis, &[2]int{incomePct, expensePct})
	if err != nil {
		return nil, err
	}
	out := make([]GoalPlan, 0, len(last))
	for _, m := range last {
		out = append(out, GoalPlan{Month: m.Month, Incomes: fromMoney(m.Income), Expenses: fromMoney(m.Expenses)})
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
