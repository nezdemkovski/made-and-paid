package actions

import (
	"cmp"
	"context"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
	"app/support/apierr"
	"app/support/reportquery"
	"app/support/tax/reports"
)

type MCPReportYear struct {
	Year int `json:"year"`
}

func (q MCPReportYear) valid() bool {
	return q.Year >= models.MinYear && q.Year <= models.MaxYear
}

type MCPReportPeriod struct {
	MCPReportYear
	Month   *int `json:"month,omitempty" jsonschema:"Month 1–12. Do not combine with quarter."`
	Quarter *int `json:"quarter,omitempty" jsonschema:"Quarter 1–4. Do not combine with month."`
}

func (q MCPReportPeriod) period() (models.ReportPeriod, int, error) {
	switch {
	case !q.valid():
		return "", 0, ErrYearNotFound
	case q.Month != nil && q.Quarter != nil, q.Month != nil && (*q.Month < 1 || *q.Month > 12), q.Quarter != nil && (*q.Quarter < 1 || *q.Quarter > 4):
		return "", 0, apierr.BadRequest("INVALID_REPORT_PERIOD", "Provide a single valid month or quarter")
	case q.Month != nil:
		return models.PeriodMonths, *q.Month, nil
	case q.Quarter != nil:
		return models.PeriodQuarters, *q.Quarter, nil
	default:
		return models.PeriodYears, 1, nil
	}
}

type MCPReportQuery struct {
	MCPReportPeriod
	Basis models.ReportBasis `json:"basis" jsonschema:"issued, taxable, paid or cashflow"`
	VAT   models.ReportVat   `json:"vat,omitempty" jsonschema:"with_vat, without_vat or vat_only. Cashflow always includes VAT."`
}

func (q MCPReportQuery) report(ctx context.Context, accountID int64, group reportquery.Grouping) (PeriodReport, error) {
	period, no, err := q.period()
	if err != nil {
		return PeriodReport{}, err
	}
	if !slices.Contains(models.ReportBases, q.Basis) || q.VAT != "" && !slices.Contains(models.ReportVats, q.VAT) {
		return PeriodReport{}, apierr.BadRequest("INVALID_REPORT_OPTIONS", "Invalid report basis or VAT mode")
	}
	opts, err := ReportOptionsOf(ctx, accountID, q.Basis, q.VAT)
	if err != nil {
		return PeriodReport{}, err
	}
	opts.Vat = entryVat(opts)
	span := reports.PeriodSpan(q.Year, reports.Period(period), no)
	ledger, err := ledgerOf(ctx, accountID, opts, reportquery.Scope{Span: span, Group: group})
	if err != nil {
		return PeriodReport{}, err
	}
	summary := reports.PeriodReport(reports.PeriodOptions{Ledger: ledger, Year: q.Year, Period: reports.Period(period), No: no})
	out := PeriodReport{From: summary.From, To: summary.To, Basis: opts.Basis, Vat: opts.Vat, Totals: periodTotals(summary.Totals)}
	if group == reportquery.Individual {
		out.Tags, err = namedTagSums(ctx, accountID, summary.Tags)
	}
	return out, err
}

type MCPFinancialSummary struct {
	From     string             `json:"from"`
	To       string             `json:"to"`
	Basis    models.ReportBasis `json:"basis"`
	VAT      models.ReportVat   `json:"vat"`
	Currency string             `json:"currency"`
	Income   string             `json:"income"`
	Expenses string             `json:"expenses"`
	Result   string             `json:"result"`
}

func MCPFinancialSummaryOf(ctx context.Context, accountID int64, q MCPReportQuery) (MCPFinancialSummary, error) {
	r, err := q.report(ctx, accountID, reportquery.Monthly)
	if err != nil {
		return MCPFinancialSummary{}, err
	}
	return mcpFinancialSummary(ctx, r), nil
}

func mcpFinancialSummary(ctx context.Context, r PeriodReport) MCPFinancialSummary {
	return MCPFinancialSummary{
		From: r.From, To: r.To, Basis: r.Basis, VAT: r.Vat, Currency: string(reportCurrency(ctx)),
		Income: r.Totals.Income.String(), Expenses: r.Totals.Expenses.String(), Result: r.Totals.Result.String(),
	}
}

type MCPTagBreakdownQuery struct {
	MCPReportQuery
	MCPPageQuery
}

type MCPTagAmount struct {
	Name     string `json:"name,omitempty"`
	Income   string `json:"income"`
	Expenses string `json:"expenses"`
}

type MCPTagBreakdown struct {
	MCPFinancialSummary
	MCPPage[MCPTagAmount]
}

func MCPTagBreakdownOf(ctx context.Context, accountID int64, q MCPTagBreakdownQuery) (MCPTagBreakdown, error) {
	page, err := mcpPage(q.Page)
	if err != nil {
		return MCPTagBreakdown{}, err
	}
	r, err := q.report(ctx, accountID, reportquery.Individual)
	if err != nil {
		return MCPTagBreakdown{}, err
	}
	slices.SortFunc(r.Tags, func(a, b TagSum) int { return cmp.Compare(ValueOr(a.TagID, 0), ValueOr(b.TagID, 0)) })
	start := min((page.Number-1)*page.Size, len(r.Tags))
	end := min(start+page.Size, len(r.Tags))
	items := make([]MCPTagAmount, 0, end-start)
	for _, tag := range r.Tags[start:end] {
		items = append(items, MCPTagAmount{Name: ValueOr(tag.Name, ""), Income: tag.Income.String(), Expenses: tag.Expenses.String()})
	}
	return MCPTagBreakdown{
		MCPFinancialSummary: mcpFinancialSummary(ctx, r),
		MCPPage:             MCPPage[MCPTagAmount]{Items: items, Page: page.Number, HasMore: end < len(r.Tags) && page.Number < mcpMaxPage},
	}, nil
}

type MCPRankingQuery struct {
	MCPReportYear
	Kind models.RankingKind `json:"kind" jsonschema:"customers, suppliers, debtors or creditors"`
	Only bool               `json:"only,omitempty" jsonschema:"Restrict customers and suppliers to paid documents or debtors and creditors to overdue documents."`
}

type MCPRankingEntry struct {
	Name   string `json:"name"`
	Amount string `json:"amount"`
	Count  int    `json:"count"`
}

type MCPRankings struct {
	MCPRankingQuery
	Currency string            `json:"currency"`
	Rows     []MCPRankingEntry `json:"rows"`
}

func MCPRankingsOf(ctx context.Context, accountID int64, q MCPRankingQuery) (MCPRankings, error) {
	if !q.valid() {
		return MCPRankings{}, ErrYearNotFound
	}
	if !slices.Contains(models.RankingKinds, q.Kind) {
		return MCPRankings{}, apierr.BadRequest("INVALID_RANKING_KIND", "Invalid ranking kind")
	}
	rows, err := RankingOf(ctx, accountID, q.Year, q.Kind, q.Only, mcpPageSize)
	if err != nil {
		return MCPRankings{}, err
	}
	out := MCPRankings{MCPRankingQuery: q, Currency: string(reportCurrency(ctx)), Rows: make([]MCPRankingEntry, len(rows))}
	for i, r := range rows {
		out.Rows[i] = MCPRankingEntry{Name: r.Name, Amount: r.Amount.String(), Count: r.Count}
	}
	return out, nil
}

type MCPGoal struct {
	Plan       string `json:"plan"`
	Actual     string `json:"actual"`
	Difference string `json:"difference"`
	Fulfilment string `json:"fulfilment,omitempty"`
}

type MCPGoalProgress struct {
	Year     int              `json:"year"`
	Basis    models.GoalBasis `json:"basis"`
	Currency string           `json:"currency"`
	Planned  bool             `json:"planned"`
	Income   MCPGoal          `json:"income"`
	Expenses MCPGoal          `json:"expenses"`
	Profit   MCPGoal          `json:"profit"`
}

func mcpGoal(r GoalRow) MCPGoal {
	out := MCPGoal{Plan: r.Plan.String(), Actual: r.Actual.String(), Difference: r.Difference.String()}
	if r.Fulfilment != nil {
		out.Fulfilment = r.Fulfilment.String()
	}
	return out
}

func MCPGoalProgressOf(ctx context.Context, accountID int64, q MCPReportYear) (MCPGoalProgress, error) {
	if !q.valid() {
		return MCPGoalProgress{}, ErrYearNotFound
	}
	r, err := GoalsOf(ctx, accountID, q.Year)
	if err != nil {
		return MCPGoalProgress{}, err
	}
	return MCPGoalProgress{
		Year: r.Year, Basis: r.Basis, Currency: string(reportCurrency(ctx)), Planned: r.Planned,
		Income: mcpGoal(r.Series.Invoices.Total), Expenses: mcpGoal(r.Series.Expenses.Total), Profit: mcpGoal(r.Series.Profits.Total),
	}, nil
}

type MCPExport struct {
	ID        int64               `json:"id"`
	Kind      models.ExportKind   `json:"kind"`
	Format    models.ExportFormat `json:"format"`
	Status    models.ExportStatus `json:"status"`
	Count     int                 `json:"count"`
	CreatedAt time.Time           `json:"created_at"`
}

func MCPExportsOf(ctx context.Context, accountID int64, input MCPPageQuery) (MCPPage[MCPExport], error) {
	q := db.Table("exports").Select("id", "kind", "format", "status", "count", "created_at").WhereEq("account_id", accountID).
		WhereRaw("coalesce(filters->>'invoice_bundle', 'false') = ?", "false").WhereGe("created_at", date.Now(ctx).Add(-exportsKeptFor)).
		Latest().OrderByDesc("id")
	return mcpRows[MCPExport](ctx, q, input.Page)
}
