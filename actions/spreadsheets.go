package actions

import (
	"context"
	"fmt"
	"regexp"
	"strconv"

	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/languages"
	"app/models"
	"app/support/spreadsheet"
	"app/support/tax/country"
)

var (
	quarterKey = regexp.MustCompile(`^(\d{4})-Q(\d)$`)
	monthKey   = regexp.MustCompile(`^(\d{4})-(\d{2})$`)
)

func reportRowLabel(ctx context.Context, key string) string {
	if m := quarterKey.FindStringSubmatch(key); m != nil {
		return lang.Get(ctx, "calendar.quarter", "quarter", m[2], "year", m[1])
	}
	if m := monthKey.FindStringSubmatch(key); m != nil {
		month, _ := strconv.Atoi(m[2])
		return lang.Get(ctx, "calendar.monthYear", "month", lang.Get(ctx, "calendar.month."+strconv.Itoa(month)), "year", m[1])
	}
	return key
}

func optionalNumber(d *numeric.Decimal) spreadsheet.Cell {
	if d == nil {
		return spreadsheet.Text("")
	}
	return spreadsheet.Number(d.String())
}

func YearReportSheet(ctx context.Context, accountID int64, f ReportFilters, requested string) ([]byte, string, error) {
	if language, ok := languages.Match(requested, languages.Communication()); ok {
		ctx = languages.In(ctx, language)
	} else if personal, err := withPersonalLanguage(ctx); err != nil {
		return nil, "", err
	} else {
		ctx = personal
	}
	report, err := YearReportOf(ctx, accountID, f)
	if err != nil {
		return nil, "", err
	}
	f = report.Filters()
	yoy := lang.Get(ctx, "exports.statistics.yoy")
	rows := [][]spreadsheet.Cell{spreadsheet.Texts(
		lang.Get(ctx, "exports.statistics.period"), lang.Get(ctx, "exports.statistics.income"), yoy,
		lang.Get(ctx, "exports.statistics.expenses"), yoy, lang.Get(ctx, "exports.statistics.result"), yoy,
	)}
	row := func(label string, r ReportRow) []spreadsheet.Cell {
		return []spreadsheet.Cell{
			spreadsheet.Text(label), spreadsheet.Number(r.Income.String()), optionalNumber(r.IncomeYoy),
			spreadsheet.Number(r.Expenses.String()), optionalNumber(r.ExpensesYoy), spreadsheet.Number(r.Result.String()),
			optionalNumber(r.ResultYoy),
		}
	}
	for _, r := range report.Rows {
		rows = append(rows, row(reportRowLabel(ctx, r.Key), r))
	}
	rows = append(rows, row(lang.Get(ctx, "exports.columns.total"), report.Totals))
	data, err := spreadsheet.XLSX(spreadsheet.Sheet{
		Name: lang.Get(ctx, "exports.statistics.sheet", "year", f.Year), Rows: rows, BoldLastRow: true, Widths: []float64{22, 16, 16, 16, 16, 16, 16},
	})
	suffix := ""
	if f.Basis != models.ReportIssued {
		suffix = "-" + string(f.Basis)
	}
	return data, fmt.Sprintf("%s-%d-%s%s.xlsx", lang.Get(ctx, "exports.statistics.file"), f.Year, f.Period, suffix), err
}

func filingAmount(v *int64) spreadsheet.Cell {
	if v == nil {
		return spreadsheet.Text("")
	}
	return spreadsheet.Number(strconv.FormatInt(*v, 10))
}

func vatOverviewSheet(overview country.VATOverview) ([]byte, error) {
	documents := [][]spreadsheet.Cell{spreadsheet.Texts(overview.DocumentColumns...)}
	for _, document := range overview.Documents {
		row := spreadsheet.Texts(document.Labels...)
		deduction := spreadsheet.Text("")
		if document.DeductionPercent != nil {
			deduction = spreadsheet.Int(*document.DeductionPercent)
		}
		row = append(row, deduction)
		for _, amount := range document.Amounts {
			cell := spreadsheet.Text("")
			if !amount.IsZero() {
				cell = spreadsheet.Number(amount.Round().String())
			}
			row = append(row, cell)
		}
		documents = append(documents, row)
	}
	vatReturn := [][]spreadsheet.Cell{spreadsheet.Texts("Řádek", "Popis", "Základ daně", "Daň")}
	for _, row := range overview.ReturnRows {
		vatReturn = append(vatReturn, []spreadsheet.Cell{spreadsheet.Text(row.Number), spreadsheet.Text(row.Label), filingAmount(row.Base), filingAmount(row.Tax)})
	}
	return spreadsheet.XLSX(
		spreadsheet.Sheet{Name: "Doklady", Rows: documents, Widths: []float64{10, 16, 14, 32, 16, 10, 12, 14, 28, 14, 12, 14, 12, 14, 12, 14}},
		spreadsheet.Sheet{Name: "Přiznání k DPH", Rows: vatReturn, Widths: []float64{8, 62, 16, 14}},
	)
}

func ExpenseGeneratorsSheet(ctx context.Context, accountID int64) ([]byte, string, error) {
	ctx, err := withPersonalLanguage(ctx)
	if err != nil {
		return nil, "", err
	}
	list, err := model.Query[models.ExpenseGenerator]().WhereEq("account_id", accountID).OrderByDesc("active").OrderByDesc("id").Get(ctx)
	if err != nil {
		return nil, "", err
	}
	views, err := ExpenseGeneratorViews(ctx, accountID, list)
	if err != nil {
		return nil, "", err
	}
	rows := [][]spreadsheet.Cell{columnHeader(ctx, "",
		"name", "supplier", "active", "createAs", "start", "interval", "unit", "nextCreation", "end", "currency", "excludingTax", "total",
	)}
	for _, g := range views {
		as := lang.Get(ctx, "exports.expenseGenerators.expense")
		if g.Draft {
			as = lang.Get(ctx, "exports.expenseGenerators.draft")
		}
		unit := recurrenceUnitLabel(ctx, g.PeriodUnit, g.PeriodCount)
		startOn := g.StartOn
		rows = append(rows, []spreadsheet.Cell{
			spreadsheet.Text(g.Name), spreadsheet.OptionalText(g.ContactName), spreadsheet.Text(yesNo(ctx, g.Active)), spreadsheet.Text(as),
			dateCell(&startOn), spreadsheet.Int(g.PeriodCount), spreadsheet.Text(unit), dateCell(g.NextOccurrenceOn), dateCell(g.EndOn),
			spreadsheet.Text(g.Currency), spreadsheet.Number(g.Subtotal.String()), spreadsheet.Number(g.Total.String()),
		})
	}
	data, err := spreadsheet.XLSX(spreadsheet.Sheet{Name: lang.Get(ctx, "exports.expenseGenerators.sheet"), Rows: rows})
	return data, lang.Get(ctx, "exports.expenseGenerators.file"), err
}

func recurrenceUnitLabel(ctx context.Context, unit models.RecurrenceUnit, count int) string {
	return lang.Choice(ctx, count, "exports.recurrence."+string(unit), "exports.recurrence."+string(unit))
}
