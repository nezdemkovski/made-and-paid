package actions

import (
	"context"
	"strings"

	"github.com/invopop/gobl/num"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/apierr"
	"app/support/money"
	"app/support/reportquery"
	"app/support/tax/reports"
)

func percentOfWhole(p int) *num.Percentage {
	v := num.MakePercentage(int64(p), 2)
	return &v
}

func monthlyActuals(ctx context.Context, accountID int64, year int, basis models.GoalBasis, pct *[2]int) ([]reports.MonthSum, error) {
	opts, err := ReportOptionsOf(ctx, accountID, models.ReportBasis(basis), "")
	if err != nil {
		return nil, err
	}
	ledger, err := ledgerOf(ctx, accountID, opts, reportquery.Scope{Span: reports.MonthlyWindow(year), Group: reportquery.Monthly})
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
