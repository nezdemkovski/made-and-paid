package actions

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/invopop/gobl/currency"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/support/money"
	"app/support/reportquery"
	"app/support/tax/decimal"
	"app/support/tax/reports"
)

const (
	chartBuckets        = 6
	latestInvoices      = 6
	forecastDays        = 30
	forecastWeekDays    = 7
	forecastLastWeekDay = 21
)

var DefaultDashboardLayout = []DashboardWidget{
	{Content: models.PanelQuickLinks},
	{Content: models.PanelUnpaidInvoicesAndExpenses},
	{Content: models.PanelDrafts},
	{Content: models.PanelChart, Variant: new(models.ChartIssuedOn)},
	{Content: models.PanelLatestInvoices},
	{Content: models.PanelTaxOverview},
	{Content: models.PanelBankAccountBalances},
	{Content: models.PanelTodos},
}

var chartBases = map[models.DashboardChart]models.ReportBasis{
	models.ChartIssuedOn:              models.ReportIssued,
	models.ChartTaxableFulfillmentDue: models.ReportTaxable,
	models.ChartPaidOn:                models.ReportPaid,
	models.ChartCashflow:              models.ReportCashflow,
	models.ChartIssuedOnWithUnpaid:    models.ReportIssued,
}

type DashboardWidget struct {
	Links   []models.DashboardLink `json:"links,omitempty"`
	Cell    *models.DashboardCell  `json:"cell,omitempty"`
	Content models.DashboardPanel  `json:"content"`
	Variant *models.DashboardChart `json:"variant,omitempty"`
}

func (w *DashboardWidget) Rules() validation.Rules {
	return validation.For(w,
		rule.Field(&w.Links, rule.Max(20), rule.When(w.Content != models.PanelQuickLinks, rule.Prohibited)),
		rule.Field(&w.Content, rule.Required, rule.In(models.DashboardPanels...)),
		rule.Field(&w.Variant, rule.In(models.DashboardCharts...)),
		rule.Field(&w.Cell, rule.When(!w.Content.Sizes().Allows(w.Cell), rule.Prohibited)),
	)
}

type DashboardLayoutForm struct {
	Widgets []DashboardWidget `json:"widgets"`
}

func (f *DashboardLayoutForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Widgets, rule.Required, rule.Max(20), rule.Func(f.distinctWidgets)))
}

func (f *DashboardLayoutForm) distinctWidgets(_ context.Context, field validation.Field) error {
	type key struct {
		panel   models.DashboardPanel
		variant models.DashboardChart
	}
	seen := map[key]bool{}
	for _, widget := range f.Widgets {
		k := key{panel: widget.Content}
		if variant := chartVariant(widget); variant != nil {
			k.variant = *variant
		}
		if seen[k] {
			return field.Fail("Choose each widget only once.")
		}
		seen[k] = true
	}
	return nil
}

type DashboardLayout struct {
	Widgets []DashboardWidget `json:"widgets"`
	Custom  bool              `json:"custom"`
}

func (l DashboardLayout) Has(panel models.DashboardPanel) bool {
	for _, w := range l.Widgets {
		if w.Content == panel {
			return true
		}
	}
	return false
}

func (l DashboardLayout) ChartVariants() []models.DashboardChart {
	out := []models.DashboardChart{}
	seen := map[models.DashboardChart]bool{}
	for _, w := range l.Widgets {
		if w.Content == models.PanelChart && w.Variant != nil && !seen[*w.Variant] {
			seen[*w.Variant] = true
			out = append(out, *w.Variant)
		}
	}
	return out
}

func (l DashboardLayout) Visible(panels []models.DashboardPanel) DashboardLayout {
	out := DashboardLayout{Widgets: []DashboardWidget{}, Custom: l.Custom}
	allowed := map[models.DashboardPanel]bool{}
	for _, p := range panels {
		allowed[p] = true
	}
	for _, w := range l.Widgets {
		if allowed[w.Content] {
			out.Widgets = append(out.Widgets, w)
		}
	}
	return out
}

func chartVariant(w DashboardWidget) *models.DashboardChart {
	if w.Content != models.PanelChart {
		return nil
	}
	if w.Variant == nil {
		return new(models.ChartIssuedOn)
	}
	return w.Variant
}

func DashboardLayoutOf(ctx context.Context) (DashboardLayout, error) {
	member, _ := models.CurrentMembership(ctx)
	widgets, err := db.Table("dashboard_layouts").WhereEq("membership_id", member.ID).Value[db.JSON[[]DashboardWidget]](ctx, "widgets")
	if db.IsNotFound(err) {
		return DashboardLayout{Widgets: DefaultDashboardLayout}, nil
	}
	if err != nil {
		return DashboardLayout{}, err
	}
	return DashboardLayout{Widgets: widgets.V, Custom: true}, nil
}

func SaveDashboardLayout(ctx context.Context, widgets []DashboardWidget) error {
	member, _ := models.CurrentMembership(ctx)
	panels := DashboardPanelsOf(ctx)
	for i, widget := range widgets {
		if !slices.Contains(panels, widget.Content) {
			if !slices.Contains(dashboardPanelsForCountry(ctx), widget.Content) {
				return ErrCountryUnsupported
			}
			return auth.Deny("You cannot use this dashboard widget.")
		}
		widgets[i].Variant = chartVariant(widget)
	}
	now := date.Now(ctx)
	_, err := db.Table("dashboard_layouts").Upsert(ctx, []db.Values{{
		"membership_id": member.ID, "widgets": db.NewJSON(widgets),
		"created_at": now, "updated_at": now,
	}}, []string{"membership_id"}, []string{"widgets", "updated_at"})
	return err
}

func ResetDashboardLayout(ctx context.Context) error {
	member, _ := models.CurrentMembership(ctx)
	_, err := db.Table("dashboard_layouts").WhereEq("membership_id", member.ID).Delete(ctx)
	return err
}

type DashboardBucket struct {
	Key      string          `json:"key"`
	Income   numeric.Decimal `json:"income"`
	Expenses numeric.Decimal `json:"expenses"`
	Profit   numeric.Decimal `json:"profit"`
	Unpaid   numeric.Decimal `json:"unpaid"`
}

type DashboardChartData struct {
	Variant models.DashboardChart `json:"variant"`
	Period  models.ReportPeriod   `json:"period"`
	Buckets []DashboardBucket     `json:"buckets"`
}

func lastKeys(today date.Date, period models.ReportPeriod) []string {
	keys := make([]string, chartBuckets)
	for i := range keys {
		offset := chartBuckets - 1 - i
		switch period {
		case models.PeriodYears:
			keys[i] = strconv.Itoa(today.Year - offset)
		case models.PeriodQuarters:
			d := today.AddMonths(-3 * offset)
			keys[i] = fmt.Sprintf("%d-Q%d", d.Year, (int(d.Month)+2)/3)
		default:
			d := today.AddMonths(-offset)
			keys[i] = fmt.Sprintf("%d-%02d", d.Year, d.Month)
		}
	}
	return keys
}

type owedRow struct {
	DocumentType string  `db:"document_type"`
	IssuedOn     string  `db:"issued_on"`
	DueOn        *string `db:"due_on"`
	Owed         string  `db:"owed"`
	Total        string  `db:"total"`
	Vat          string  `db:"vat"`
}

func (o owedRow) money(ctx context.Context) decimal.Money {
	return decimal.NewMoney(decimal.MustParse(o.Owed)).In(reportCurrency(ctx))
}

func unpaidInvoices(accountID int64) *db.Query {
	return db.Table("invoices as i").WhereEq("i.account_id", accountID).WhereRaw(liveInvoice).WhereIn("i.status", models.UnpaidInvoiceStatuses)
}

func unpaidInvoiceEntries(ctx context.Context, accountID int64, vat models.ReportVat, span reports.Span) ([]reports.Entry, error) {
	rows, err := owedInvoices(ctx, accountID)
	if err != nil {
		return nil, err
	}
	out := []reports.Entry{}
	for _, r := range rows {
		owed := decimal.MustParse(r.Owed)
		if !slices.Contains(issuedIncomeTypes, models.DocumentType(r.DocumentType)) || !owed.IsPositive() || r.IssuedOn < span.From || r.IssuedOn > span.To {
			continue
		}
		if vat == models.ReportWithoutVat {
			total := decimal.MustParse(r.Total)
			owed = decimal.Proportion(decimal.Share{Amount: decimal.Sub(total, decimal.MustParse(r.Vat)), Part: owed, Total: total})
		}
		out = append(out, reports.Entry{Kind: reports.EntryInvoice, Date: r.IssuedOn, Amount: decimal.NewMoney(owed).In(reportCurrency(ctx))})
	}
	return out, nil
}

type dashboardLedgerKey struct {
	AccountID int64
	Basis     models.ReportBasis
	Period    models.ReportPeriod
}

var dashboardLedger = laravel.OnceFor(func(ctx context.Context, key dashboardLedgerKey) (reports.Ledger, error) {
	vat, err := DefaultReportVat(ctx, key.AccountID)
	if err != nil {
		return reports.Ledger{}, err
	}
	keys := lastKeys(models.Today(ctx), key.Period)
	return ledgerOf(ctx, key.AccountID, ReportOptions{Basis: key.Basis, Vat: vat}, reportquery.Scope{Span: reports.BucketsWindow(keys), Group: reportquery.Monthly})
})

func DashboardChartOf(ctx context.Context, accountID int64, variant models.DashboardChart, period models.ReportPeriod) (DashboardChartData, error) {
	if !slices.Contains(models.ReportPeriods, period) {
		period = models.PeriodMonths
	}
	ledger, err := dashboardLedger(ctx, dashboardLedgerKey{accountID, chartBases[variant], period})
	if err != nil {
		return DashboardChartData{}, err
	}
	keys := lastKeys(models.Today(ctx), period)
	opts := reports.BucketsOptions{Ledger: ledger, Keys: keys, Period: reports.Period(period)}
	if variant == models.ChartIssuedOnWithUnpaid {
		vat, err := DefaultReportVat(ctx, accountID)
		if err != nil {
			return DashboardChartData{}, err
		}
		opts.Unpaid, err = unpaidInvoiceEntries(ctx, accountID, vat, reports.BucketsWindow(keys))
		if err != nil {
			return DashboardChartData{}, err
		}
	}
	return dashboardChart(variant, period, reports.Buckets(opts)), nil
}

func dashboardChart(variant models.DashboardChart, period models.ReportPeriod, buckets []reports.Bucket) DashboardChartData {
	out := DashboardChartData{Variant: variant, Period: period, Buckets: make([]DashboardBucket, 0, len(buckets))}
	for _, b := range buckets {
		out.Buckets = append(out.Buckets, DashboardBucket{
			Key: b.Key, Income: fromMoney(b.Income), Expenses: fromMoney(b.Expenses), Profit: fromMoney(b.Profit), Unpaid: fromMoney(b.Unpaid),
		})
	}
	return out
}

type OwedSums struct {
	Unpaid       numeric.Decimal `json:"unpaid"`
	UnpaidCount  int             `json:"unpaid_count"`
	Overdue      numeric.Decimal `json:"overdue"`
	OverdueCount int             `json:"overdue_count"`
}

type UnpaidOverview struct {
	Invoices *OwedSums `json:"invoices"`
	Refunds  *OwedSums `json:"refunds"`
	Expenses *OwedSums `json:"expenses"`
}

var owedInvoices = laravel.OnceFor(func(ctx context.Context, accountID int64) ([]owedRow, error) {
	return unpaidInvoices(accountID).Select("i.document_type").SelectRaw("i.issued_on::text as issued_on, i.due_on::text as due_on").
		SelectRaw("i.remaining_local::text as owed, i.total_local::text as total, i.vat_total_local::text as vat").OrderBy("i.id").Get[owedRow](ctx)
})

var owedExpenses = laravel.OnceFor(func(ctx context.Context, accountID int64) ([]owedRow, error) {
	return db.Table("expenses as e").WhereEq("e.account_id", accountID).WhereEq("e.status", models.ExpenseOpen).WhereRaw(liveExpense).
		SelectRaw("e.issued_on::text as issued_on, e.due_on::text as due_on, e.remaining_local::text as owed").
		OrderBy("e.id").Get[owedRow](ctx)
})

func owedOf(ctx context.Context, rows []owedRow, today string) []reports.Owed {
	out := make([]reports.Owed, 0, len(rows))
	for _, r := range rows {
		out = append(out, reports.Owed{Amount: r.money(ctx), Overdue: r.DueOn != nil && *r.DueOn < today})
	}
	return out
}

func owedToAndByUs(owed []reports.Owed) (receivable, refunds []reports.Owed) {
	receivable, refunds = []reports.Owed{}, []reports.Owed{}
	for _, o := range owed {
		switch {
		case o.Amount.IsPositive():
			receivable = append(receivable, o)
		case o.Amount.IsNegative():
			o.Amount = decimal.ZeroMoney().Minus(o.Amount)
			refunds = append(refunds, o)
		}
	}
	return receivable, refunds
}

func owedSums(s reports.OwedSums) OwedSums {
	return OwedSums{Unpaid: fromMoney(s.Unpaid), UnpaidCount: s.UnpaidCount, Overdue: fromMoney(s.Overdue), OverdueCount: s.OverdueCount}
}

func UnpaidOverviewOf(ctx context.Context, accountID int64) (UnpaidOverview, error) {
	today := models.Today(ctx).String()
	canViewInvoices := models.Can(ctx, models.ViewSection(models.SectionInvoices))
	canViewExpenses := models.Can(ctx, models.ViewSection(models.SectionExpenses))
	var rows, refunds reports.Receivables
	if canViewInvoices {
		invoices, err := owedInvoices(ctx, accountID)
		if err != nil {
			return UnpaidOverview{}, err
		}
		rows.Invoices, refunds.Invoices = owedToAndByUs(owedOf(ctx, invoices, today))
	}
	if canViewExpenses {
		expenses, err := owedExpenses(ctx, accountID)
		if err != nil {
			return UnpaidOverview{}, err
		}
		rows.Expenses = owedOf(ctx, expenses, today)
	}
	s := reports.Unpaid(rows)
	var out UnpaidOverview
	if canViewInvoices {
		out.Invoices = new(owedSums(s.Invoices))
		out.Refunds = new(owedSums(reports.Unpaid(refunds).Invoices))
	}
	if canViewExpenses {
		out.Expenses = new(owedSums(s.Expenses))
	}
	return out, nil
}

func LatestInvoicesOf(ctx context.Context, accountID int64) ([]models.InvoiceListItem, error) {
	rows, err := model.Query[models.Invoice]().WhereEq("account_id", accountID).Scope(models.Issued[models.Invoice]).
		OrderByDesc("issued_on").OrderByDesc("id").Limit(latestInvoices).Get(ctx)
	if err != nil {
		return nil, err
	}
	followups, err := InvoiceFollowupsOf(ctx, accountID, rows)
	if err != nil {
		return nil, err
	}
	today := models.Today(ctx)
	out := make([]models.InvoiceListItem, 0, len(rows))
	for _, i := range rows {
		out = append(out, i.ListItem(today, followups[i.ID]))
	}
	return out, nil
}

type BankBalance struct {
	ID        int64           `json:"id" db:"id"`
	Name      string          `json:"name" db:"name"`
	Currency  string          `json:"currency" db:"currency"`
	Kind      string          `json:"kind" db:"kind"`
	Balance   numeric.Decimal `json:"balance" db:"balance"`
	UpdatedAt time.Time       `json:"updated_at" db:"updated_at"`
}

func BankBalancesOf(ctx context.Context, accountID int64) ([]BankBalance, error) {
	visibility := []models.BalanceVisibility{models.BalanceEveryone}
	if OwnsCurrentAccount(ctx) {
		visibility = append(visibility, models.BalanceOwnerOnly)
	}
	return db.Table("bank_accounts as b").
		LeftJoinOn("bank_movements as m", func(q *db.Query) *db.Query {
			return q.WhereColumn("m.bank_account_id", "=", "b.id").WhereColumn("m.account_id", "=", "b.account_id")
		}).
		WhereEq("b.account_id", accountID).WhereIn("b.balance_visibility", visibility).
		Select("b.id", "b.name", "b.currency", "b.kind").
		SelectRaw("b.initial_balance + coalesce(sum(m.amount), 0) as balance").
		SelectRaw("greatest(b.updated_at, max(m.updated_at)) as updated_at").
		GroupBy("b.id").OrderByDesc("b.kind").OrderByDesc("b.active").OrderByDesc("b.is_default").OrderBy("b.id").
		Get[BankBalance](ctx)
}

func OwnsCurrentAccount(ctx context.Context) bool {
	return models.Can(ctx, models.OwnAccount())
}

type Flow struct {
	From     string          `json:"from,omitempty"`
	To       string          `json:"to,omitempty"`
	Income   numeric.Decimal `json:"income"`
	Expenses numeric.Decimal `json:"expenses"`
	Net      numeric.Decimal `json:"net"`
}

type CashflowForecast struct {
	From                  string `json:"from"`
	To                    string `json:"to"`
	Overdue               Flow   `json:"overdue"`
	Weeks                 []Flow `json:"weeks"`
	Totals                Flow   `json:"totals"`
	RecurringCount        int    `json:"recurring_count"`
	RecurringExpenseCount int    `json:"recurring_expense_count"`
	RecurringForeign      bool   `json:"recurring_foreign"`
}

func flowOf(f reports.Flow) Flow {
	return Flow{From: f.From, To: f.To, Income: fromMoney(f.Income), Expenses: fromMoney(f.Expenses), Net: fromMoney(f.Net)}
}

func CashflowForecastOf(ctx context.Context, accountID int64) (CashflowForecast, error) {
	from := models.Today(ctx)
	to := from.AddDays(forecastDays - 1)
	invoices, err := owedInvoices(ctx, accountID)
	if err != nil {
		return CashflowForecast{}, err
	}
	expenses, err := owedExpenses(ctx, accountID)
	if err != nil {
		return CashflowForecast{}, err
	}
	generators, err := model.Query[models.Generator]().WhereEq("account_id", accountID).WhereEq("recurring", true).WhereEq("active", true).
		WhereLe("next_occurrence_on", to).OrderBy("id").Select("next_occurrence_on", "start_on", "end_on", "period_unit", "period_count", "last_day_in_month", "due", "currency", "total_local").Get[models.Generator](ctx)
	if err != nil {
		return CashflowForecast{}, err
	}
	expenseGenerators, err := model.Query[models.ExpenseGenerator]().WhereEq("account_id", accountID).WhereEq("active", true).
		WhereLe("next_occurrence_on", to).OrderBy("id").Select("next_occurrence_on", "start_on", "end_on", "period_unit", "period_count", "last_day_in_month", "due", "occurrences", "currency", "exchange_rate", "total").Get[models.ExpenseGenerator](ctx)
	if err != nil {
		return CashflowForecast{}, err
	}
	local := reportCurrency(ctx)
	incoming, outgoing := []reports.Owed{}, make([]reports.Owed, 0, len(expenses))
	for _, i := range invoices {
		switch amount := i.money(ctx); {
		case amount.IsPositive():
			incoming = append(incoming, reports.Owed{Date: *i.DueOn, Amount: amount})
		case amount.IsNegative():
			outgoing = append(outgoing, reports.Owed{Date: *i.DueOn, Amount: decimal.ZeroMoney().Minus(amount)})
		}
	}
	out := CashflowForecast{From: from.String(), To: to.String()}
	for _, g := range generators {
		schedule, amount := generatorSchedule(g), decimal.NewMoney(money.MustAmount(g.TotalLocal)).In(local)
		for next := g.NextOccurrenceOn; next != nil && !next.After(to) && (g.EndOn == nil || !next.After(*g.EndOn)); next = new(schedule.Next(*next)) {
			if !next.Before(from) {
				out.RecurringCount++
				out.RecurringForeign = out.RecurringForeign || g.Currency != string(local)
				incoming = append(incoming, reports.Owed{Date: next.AddDays(g.Due).String(), Amount: amount})
			}
		}
	}
	for _, g := range expenseGenerators {
		if g.NextOccurrenceOn == nil {
			continue
		}
		n, schedule := g.Occurrences, expenseSchedule(g)
		amount := reports.LocalAmount(reports.Conversion{
			Amount: money.MustAmount(g.Total), Rate: money.MustAmount(g.ExchangeRate), Source: currency.Code(g.Currency), Currency: local,
		})
		for _, next := range occurrencesUntil(*g.NextOccurrenceOn, to, g.EndOn, func(date.Date) date.Date {
			n++
			return schedule.Occurrence(g.StartOn, n)
		}) {
			if !next.Before(from) {
				out.RecurringExpenseCount++
				out.RecurringForeign = out.RecurringForeign || g.Currency != string(local)
				outgoing = append(outgoing, reports.Owed{Date: next.AddDays(g.Due).String(), Amount: amount})
			}
		}
	}
	for _, e := range expenses {
		on := e.IssuedOn
		if e.DueOn != nil {
			on = *e.DueOn
		}
		outgoing = append(outgoing, reports.Owed{Date: on, Amount: e.money(ctx)})
	}
	weeks := []reports.Span{}
	for start := 0; start <= forecastLastWeekDay; start += forecastWeekDays {
		end := from.AddDays(start + forecastWeekDays - 1)
		if start == forecastLastWeekDay {
			end = to
		}
		weeks = append(weeks, reports.Span{From: from.AddDays(start).String(), To: end.String()})
	}
	c := reports.CashflowOf(reports.CashflowOptions{From: from.String(), Weeks: weeks, Incoming: incoming, Outgoing: outgoing})
	out.Overdue, out.Totals = flowOf(c.Overdue), flowOf(c.Totals)
	out.Overdue.From, out.Totals.From, out.Overdue.To, out.Totals.To = "", "", "", ""
	for _, w := range c.Weeks {
		out.Weeks = append(out.Weeks, flowOf(w))
	}
	return out, nil
}

type UnavailableTaxYear struct {
	Year  int   `json:"year"`
	Years []int `json:"years"`
}

func TaxOverviewOf(ctx context.Context, accountID int64) (any, error) {
	it, err := incomeTaxOf(ctx, accountID)
	if errors.Is(err, ErrCountryUnsupported) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	year := models.Today(ctx).Year
	if years := it.IncomeTaxYears(); !slices.Contains(years, year) {
		return UnavailableTaxYear{Year: year, Years: years}, nil
	}
	return TaxEstimateOf(ctx, accountID, year)
}
