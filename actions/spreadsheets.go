package actions

import (
	"context"
	"fmt"
	"regexp"
	"strconv"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/feeds"
	"app/support/spreadsheet"
	"app/support/tax/country"
)

type SheetLanguage string

const (
	SheetCzech   SheetLanguage = "cs"
	SheetEnglish SheetLanguage = "en"
	SheetGerman  SheetLanguage = "de"
)

var SheetLanguages = []SheetLanguage{SheetCzech, SheetEnglish, SheetGerman}

type sheetLabels struct {
	file, sheet, period, income, expenses, result, yoy, total string
	months                                                    [12]string
	quarter                                                   func(q, year string) string
}

var sheetLanguages = map[feeds.Locale]SheetLanguage{feeds.Czech: SheetCzech, feeds.English: SheetEnglish, feeds.German: SheetGerman}

var yearSheetLabels = map[SheetLanguage]sheetLabels{
	SheetCzech: {
		file: "statistiky", sheet: "Statistiky", period: "Období", income: "Výnosy", expenses: "Náklady", result: "Výsledek", yoy: "Meziročně", total: "Celkem",
		months:  [12]string{"Leden", "Únor", "Březen", "Duben", "Květen", "Červen", "Červenec", "Srpen", "Září", "Říjen", "Listopad", "Prosinec"},
		quarter: func(q, year string) string { return q + ". čtvrtletí " + year },
	},
	SheetEnglish: {
		file: "statistics", sheet: "Statistics", period: "Period", income: "Revenue", expenses: "Costs", result: "Result", yoy: "Year on year", total: "Total",
		months:  [12]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
		quarter: func(q, year string) string { return "Q" + q + " " + year },
	},
	SheetGerman: {
		file: "auswertung", sheet: "Auswertung", period: "Zeitraum", income: "Erlöse", expenses: "Kosten", result: "Ergebnis", yoy: "Vorjahresvergleich", total: "Gesamt",
		months:  [12]string{"Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August", "September", "Oktober", "November", "Dezember"},
		quarter: func(q, year string) string { return q + ". Quartal " + year },
	},
}

var (
	quarterKey = regexp.MustCompile(`^(\d{4})-Q(\d)$`)
	monthKey   = regexp.MustCompile(`^(\d{4})-(\d{2})$`)
)

func (l sheetLabels) row(key string) string {
	if m := quarterKey.FindStringSubmatch(key); m != nil {
		return l.quarter(m[2], m[1])
	}
	if m := monthKey.FindStringSubmatch(key); m != nil {
		month, _ := strconv.Atoi(m[2])
		return l.months[month-1] + " " + m[1]
	}
	return key
}

func optionalNumber(d *numeric.Decimal) spreadsheet.Cell {
	if d == nil {
		return spreadsheet.Text("")
	}
	return spreadsheet.Number(d.String())
}

func YearReportSheet(ctx context.Context, accountID int64, f ReportFilters, language SheetLanguage) ([]byte, string, error) {
	l, ok := yearSheetLabels[language]
	if !ok {
		ctx, err := withPersonalLanguage(ctx)
		if err != nil {
			return nil, "", err
		}
		language = sheetLanguages[noticeLocale(ctx)]
		l = yearSheetLabels[language]
	}
	report, err := YearReportOf(ctx, accountID, f)
	if err != nil {
		return nil, "", err
	}
	f = report.Filters()
	yoy := l.yoy + " (%)"
	rows := [][]spreadsheet.Cell{spreadsheet.Texts(l.period, l.income, yoy, l.expenses, yoy, l.result, yoy)}
	row := func(label string, r ReportRow) []spreadsheet.Cell {
		return []spreadsheet.Cell{
			spreadsheet.Text(label), spreadsheet.Number(r.Income.String()), optionalNumber(r.IncomeYoy),
			spreadsheet.Number(r.Expenses.String()), optionalNumber(r.ExpensesYoy), spreadsheet.Number(r.Result.String()),
			optionalNumber(r.ResultYoy),
		}
	}
	for _, r := range report.Rows {
		rows = append(rows, row(l.row(r.Key), r))
	}
	rows = append(rows, row(l.total, report.Totals))
	data, err := spreadsheet.XLSX(spreadsheet.Sheet{
		Name: l.sheet + " " + strconv.Itoa(f.Year), Rows: rows, BoldLastRow: true, Widths: []float64{22, 16, 16, 16, 16, 16, 16},
	})
	suffix := ""
	if f.Basis != models.ReportIssued {
		suffix = "-" + string(f.Basis)
	}
	return data, fmt.Sprintf("%s-%d-%s%s.xlsx", l.file, f.Year, f.Period, suffix), err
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
	text := noticeLocale(ctx).Text
	list, err := model.Query[models.ExpenseGenerator]().WhereEq("account_id", accountID).OrderByDesc("active").OrderByDesc("id").Get(ctx)
	if err != nil {
		return nil, "", err
	}
	views, err := ExpenseGeneratorViews(ctx, accountID, list)
	if err != nil {
		return nil, "", err
	}
	var header []spreadsheet.Cell
	if noticeLocale(ctx).IsCzech() {
		header = spreadsheet.Texts(
			"Název", "Dodavatel", "Aktivní", "Vytvořit jako", "Začátek", "Interval", "Jednotka", "Příští vytvoření", "Konec", "Měna", "Bez DPH", "Celkem",
		)
	} else if noticeLocale(ctx).IsGerman() {
		header = spreadsheet.Texts(
			"Name", "Lieferant", "Aktiv", "Erstellen als", "Beginn", "Intervall", "Einheit", "Nächste Erstellung", "Ende", "Währung",
			"Netto", "Gesamt",
		)
	} else {
		header = spreadsheet.Texts(
			"Name", "Supplier", "Active", "Create as", "Start", "Interval", "Unit", "Next date", "End", "Currency",
			"Subtotal", "Total",
		)
	}
	rows := [][]spreadsheet.Cell{header}
	for _, g := range views {
		as := text("Náklad", "Expense", "Ausgabe")
		if g.Draft {
			as = text("Koncept", "Draft", "Entwurf")
		}
		unit := recurrenceUnitLabel(ctx, g.PeriodUnit, g.PeriodCount)
		startOn := g.StartOn
		rows = append(rows, []spreadsheet.Cell{
			spreadsheet.Text(g.Name), spreadsheet.OptionalText(g.ContactName), spreadsheet.Text(yesNo(ctx, g.Active)), spreadsheet.Text(as),
			dateCell(&startOn), spreadsheet.Int(g.PeriodCount), spreadsheet.Text(unit), dateCell(g.NextOccurrenceOn), dateCell(g.EndOn),
			spreadsheet.Text(g.Currency), spreadsheet.Number(g.Subtotal.String()), spreadsheet.Number(g.Total.String()),
		})
	}
	data, err := spreadsheet.XLSX(spreadsheet.Sheet{Name: text("Pravidelné náklady", "Recurring expenses", "Wiederkehrende Ausgaben"), Rows: rows})
	return data, text("pravidelne-naklady.xlsx", "recurring-expenses.xlsx", "wiederkehrende-ausgaben.xlsx"), err
}

func recurrenceUnitLabel(ctx context.Context, unit models.RecurrenceUnit, count int) string {
	text := noticeLocale(ctx).Text
	if unit == models.RecurrenceDay {
		switch count {
		case 1:
			return text("den", "day", "Tag")
		case 2, 3, 4:
			return text("dny", "days", "Tage")
		default:
			return text("dní", "days", "Tage")
		}
	}
	switch count {
	case 1:
		return text("měsíc", "month", "Monat")
	case 2, 3, 4:
		return text("měsíce", "months", "Monate")
	default:
		return text("měsíců", "months", "Monate")
	}
}
