package reports

import (
	"fmt"
	"sort"
	"strconv"

	"github.com/invopop/gobl/num"

	"app/support/tax/decimal"
)

const totalKey = "total"

const untaggedKey = "none"

func Sum(amounts []decimal.Money) decimal.Money {
	s := decimal.ZeroMoney()
	for _, a := range amounts {
		s = s.Plus(a)
	}
	return s.Round()
}

type Row struct {
	Key          string
	Income       decimal.Money
	Expenses     decimal.Money
	Result       decimal.Money
	PrevIncome   decimal.Money
	PrevExpenses decimal.Money
	PrevResult   decimal.Money
	IncomeYoy    *decimal.Money
	ExpensesYoy  *decimal.Money
	ResultYoy    *decimal.Money
}

type Sums struct {
	Income   decimal.Money
	Expenses decimal.Money
}

func (s Sums) orZero() Sums { return Sums{s.Income.OrZero(), s.Expenses.OrZero()} }

func (s Sums) result() decimal.Money { return s.Income.Minus(s.Expenses) }

type Totals struct {
	Income   decimal.Money
	Expenses decimal.Money
	Result   decimal.Money
}

func (s Sums) totals() Totals {
	return Totals{s.Income.Round(), s.Expenses.Round(), s.result().Round()}
}

type yearOnYear struct {
	key      string
	current  Sums
	previous Sums
}

func (y yearOnYear) row() Row {
	c, p := y.current.orZero(), y.previous.orZero()
	return Row{
		Key: y.key, Income: c.Income.Round(), Expenses: c.Expenses.Round(), Result: c.result().Round(),
		PrevIncome: p.Income.Round(), PrevExpenses: p.Expenses.Round(), PrevResult: p.result().Round(),
		IncomeYoy:   change{c.Income, p.Income}.percent(),
		ExpensesYoy: change{c.Expenses, p.Expenses}.percent(),
		ResultYoy:   change{c.result(), p.result()}.percent(),
	}
}

type YearOptions struct {
	Ledger
	Year   int
	Period Period
}

type YearTable struct {
	Rows   []Row
	Totals Row
}

func Year(opts YearOptions) YearTable {
	inc, exp := sumBy(opts.Income, opts.Period), sumBy(opts.Costs, opts.Period)
	var t YearTable
	cur, prev := Sums{decimal.ZeroMoney(), decimal.ZeroMoney()}, Sums{decimal.ZeroMoney(), decimal.ZeroMoney()}
	for _, key := range reportKeys(opts.Year, opts.Period) {
		pk := prevKeyOf(key, opts.Period)
		r := yearOnYear{key: key, current: Sums{inc[key], exp[key]}, previous: Sums{inc[pk], exp[pk]}}.row()
		t.Rows = append(t.Rows, r)
		cur = Sums{cur.Income.Plus(r.Income), cur.Expenses.Plus(r.Expenses)}
		prev = Sums{prev.Income.Plus(r.PrevIncome), prev.Expenses.Plus(r.PrevExpenses)}
	}
	if opts.Period == Years {
		prev = Sums{decimal.ZeroMoney(), decimal.ZeroMoney()}
	}
	t.Totals = yearOnYear{key: totalKey, current: cur, previous: prev}.row()
	return t
}

type TagSum struct {
	TagID        *int
	Income       decimal.Money
	Expenses     decimal.Money
	IncomeShare  decimal.Money
	ExpenseShare decimal.Money
}

const tagShareScale = 1

func tagShare(amount decimal.Money, total num.Amount) decimal.Money {
	if !amount.IsPositive() || !total.IsPositive() {
		return decimal.ZeroMoney()
	}
	return decimal.NewMoney(decimal.Div(decimal.Mul(amount.Amount, hundred), total).Rescale(tagShareScale))
}

func tagSums(l Ledger) []TagSum {
	type acc struct {
		id   *int
		i, e decimal.Money
	}
	sums := map[string]*acc{}
	bucket := func(e Entry) *acc {
		k := untaggedKey
		if e.TagID != nil {
			k = strconv.Itoa(*e.TagID)
		}
		a, ok := sums[k]
		if !ok {
			a = &acc{id: e.TagID, i: decimal.ZeroMoney(), e: decimal.ZeroMoney()}
			sums[k] = a
		}
		return a
	}
	for _, e := range l.Income {
		a := bucket(e)
		a.i = a.i.Plus(e.Amount)
	}
	for _, e := range l.Costs {
		a := bucket(e)
		a.e = a.e.Plus(e.Amount)
	}
	out := make([]TagSum, 0, len(sums))
	income, expenses := decimal.Zero(), decimal.Zero()
	for _, a := range sums {
		row := TagSum{TagID: a.id, Income: a.i.Round(), Expenses: a.e.Round()}
		income = decimal.Add(income, decimal.Max(row.Income.Amount, decimal.Zero()))
		expenses = decimal.Add(expenses, decimal.Max(row.Expenses.Amount, decimal.Zero()))
		out = append(out, row)
	}
	for i := range out {
		out[i].IncomeShare = tagShare(out[i].Income, income)
		out[i].ExpenseShare = tagShare(out[i].Expenses, expenses)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].TagID == nil || out[j].TagID == nil {
			return out[i].TagID == nil && out[j].TagID != nil
		}
		return out[i].Income.Plus(out[i].Expenses).Compare(out[j].Income.Plus(out[j].Expenses).Amount) > 0
	})
	return out
}

type PeriodOptions struct {
	Ledger
	Year   int
	Period Period
	No     int
}

type HistoryRow struct {
	Year int
	Key  string
	Totals
}

type PeriodSummary struct {
	Key     string
	No      int
	From    string
	To      string
	Totals  Totals
	Tags    []TagSum
	History []HistoryRow
}

func PeriodReport(opts PeriodOptions) PeriodSummary {
	key := periodKey(opts.Year, opts.Period, opts.No)
	span := spanOf(key)
	l := Ledger{Income: inSpan(opts.Income, span), Costs: inSpan(opts.Costs, span)}
	s := PeriodSummary{Key: key, No: opts.No, From: span.From, To: span.To}
	if opts.Period == Years {
		s.No = 1
	}
	s.Totals = Sums{total(l.Income), total(l.Costs)}.totals()
	s.Tags = tagSums(l)
	for i := range historyYears {
		y := opts.Year - historyYears + 1 + i
		k := periodKey(y, opts.Period, opts.No)
		sp := spanOf(k)
		s.History = append(s.History, HistoryRow{y, k, Sums{total(inSpan(opts.Income, sp)), total(inSpan(opts.Costs, sp))}.totals()})
	}
	return s
}

type TagOptions struct {
	Ledger
	Year   int
	Period Period
	TagID  *int
}

type MonthRow struct {
	Key      string
	Label    string
	Income   decimal.Money
	Expenses decimal.Money
	Profit   decimal.Money
}

type DocumentSum struct {
	Kind        EntryKind
	ID          int
	Date        string
	AmountLocal decimal.Money
}

type TagYear struct {
	Months    []MonthRow
	Totals    Totals
	Tags      []TagSum
	Documents []DocumentSum
}

func hasTag(e Entry, tag *int) bool {
	return (e.TagID == nil && tag == nil) || (e.TagID != nil && tag != nil && *e.TagID == *tag)
}

func withTag(list []Entry, tag *int) []Entry {
	out := []Entry{}
	for _, e := range list {
		if hasTag(e, tag) {
			out = append(out, e)
		}
	}
	return out
}

func Tag(opts TagOptions) TagYear {
	span := yearSpan(opts.Year)
	yi, ye := inSpan(opts.Income, span), inSpan(opts.Costs, span)
	inc, exp := withTag(yi, opts.TagID), withTag(ye, opts.TagID)
	period := opts.Period
	if period == "" {
		period = Months
	}
	var t TagYear
	im, em := sumBy(withTag(opts.Income, opts.TagID), period), sumBy(withTag(opts.Costs, opts.TagID), period)
	for _, key := range reportKeys(opts.Year, period) {
		i, e := im[key].Round(), em[key].Round()
		t.Months = append(t.Months, MonthRow{key, key, i, e, i.Minus(e).Round()})
	}
	t.Totals = Sums{total(inc), total(exp)}.totals()
	t.Tags = tagSums(Ledger{Income: yi, Costs: ye})
	docs := map[string]*DocumentSum{}
	var order []string
	for _, e := range append(append([]Entry{}, inc...), exp...) {
		k := fmt.Sprintf("%s:%d", e.Kind, e.ID)
		d, ok := docs[k]
		if !ok {
			d = &DocumentSum{Kind: e.Kind, ID: e.ID, Date: e.Date, AmountLocal: decimal.ZeroMoney()}
			docs[k] = d
			order = append(order, k)
		}
		d.AmountLocal = d.AmountLocal.Plus(e.Amount)
		if e.Date > d.Date {
			d.Date = e.Date
		}
	}
	t.Documents = []DocumentSum{}
	for _, k := range order {
		d := *docs[k]
		d.AmountLocal = d.AmountLocal.Round()
		t.Documents = append(t.Documents, d)
	}
	sort.SliceStable(t.Documents, func(i, j int) bool {
		a, c := t.Documents[i], t.Documents[j]
		if a.Date == c.Date {
			return a.ID > c.ID
		}
		return a.Date > c.Date
	})
	return t
}

type RankRow struct {
	SubjectID *int
	Name      string
	Amount    decimal.Money
	Count     int
}

type rankKey struct {
	id   int
	name string
}

type Ranking struct {
	index map[rankKey]int
	rows  []RankRow
}

func (ranking *Ranking) Add(r Entry) {
	key := rankKey{name: r.Name}
	if r.SubjectID != nil && *r.SubjectID != 0 {
		key = rankKey{id: *r.SubjectID}
	}
	if ranking.index == nil {
		ranking.index = make(map[rankKey]int)
	}
	i, ok := ranking.index[key]
	if !ok {
		i = len(ranking.rows)
		ranking.index[key] = i
		ranking.rows = append(ranking.rows, RankRow{SubjectID: r.SubjectID, Name: r.Name, Amount: decimal.ZeroMoney()})
	}
	g := &ranking.rows[i]
	g.Amount = g.Amount.Plus(r.Amount)
	g.Count++
}

func (ranking Ranking) Rows(limit int) []RankRow {
	rows := make([]RankRow, 0, len(ranking.rows))
	for _, g := range ranking.rows {
		g.Amount = g.Amount.Round()
		if g.Amount.IsPositive() {
			rows = append(rows, g)
		}
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Amount.Compare(rows[j].Amount.Amount) > 0 })
	if limit > 0 && len(rows) > limit {
		rows = rows[:limit]
	}
	return rows
}

type MonthlyOptions struct {
	Ledger
	Year       int
	IncomePct  *num.Percentage
	ExpensePct *num.Percentage
}

type MonthSum struct {
	Month    int
	Income   decimal.Money
	Expenses decimal.Money
}

type MonthlySummary struct {
	Months []MonthSum
	Total  Totals
}

func adjust(m decimal.Money, p *num.Percentage) decimal.Money {
	if p == nil {
		return m
	}
	v := decimal.Add(m.Amount, decimal.Mul(m.Amount, p.Base())).Rescale(0)
	if v.IsNegative() {
		v = num.MakeAmount(0, 0)
	}
	return decimal.NewMoney(v)
}

func Monthly(opts MonthlyOptions) MonthlySummary {
	span := yearSpan(opts.Year)
	im, em := sumBy(inSpan(opts.Income, span), Months), sumBy(inSpan(opts.Costs, span), Months)
	var s MonthlySummary
	sums := Sums{decimal.ZeroMoney(), decimal.ZeroMoney()}
	for m := 1; m <= monthsInYear; m++ {
		key := fmt.Sprintf("%d-%02d", opts.Year, m)
		i, e := im[key].Round(), em[key].Round()
		sums = Sums{sums.Income.Plus(i), sums.Expenses.Plus(e)}
		s.Months = append(s.Months, MonthSum{m, adjust(i, opts.IncomePct), adjust(e, opts.ExpensePct)})
	}
	s.Total = sums.totals()
	return s
}

type GoalMonth struct {
	Incomes        decimal.Money
	Expenses       decimal.Money
	ActualIncome   decimal.Money
	ActualExpenses decimal.Money
}

type GoalRow struct {
	Plan       decimal.Money
	Actual     decimal.Money
	Difference decimal.Money
	Fulfilment *decimal.Money
	Behind     bool
}

type GoalSeries struct {
	Months []GoalRow
	Total  GoalRow
}

type Goals struct {
	Invoices GoalSeries
	Expenses GoalSeries
	Profits  GoalSeries
}

type goal struct {
	plan   decimal.Money
	actual decimal.Money
}

type goalTab struct {
	pick         func(GoalMonth) goal
	lessIsBetter bool
}

func (t goalTab) row(g goal) GoalRow {
	plan, actual := g.plan.OrZero(), g.actual.OrZero()
	r := GoalRow{Plan: plan.Round(), Actual: actual.Round(), Difference: actual.Minus(plan).Round()}
	if !plan.IsZero() {
		f := decimal.NewMoney(decimal.Proportion(decimal.Share{Amount: hundred, Part: actual.Amount, Total: plan.Amount}))
		r.Fulfilment = &f
	}
	if t.lessIsBetter {
		r.Behind = actual.Compare(plan.Amount) > 0
	} else {
		r.Behind = actual.Compare(plan.Amount) < 0
	}
	return r
}

func (t goalTab) series(months []GoalMonth) GoalSeries {
	s := GoalSeries{}
	sum := goal{decimal.ZeroMoney(), decimal.ZeroMoney()}
	for _, m := range months {
		r := t.row(t.pick(m))
		s.Months = append(s.Months, r)
		sum = goal{sum.plan.Plus(r.Plan), sum.actual.Plus(r.Actual)}
	}
	s.Total = t.row(sum)
	return s
}

func GoalsOf(months []GoalMonth) Goals {
	return Goals{
		Invoices: goalTab{pick: func(m GoalMonth) goal { return goal{m.Incomes, m.ActualIncome} }}.series(months),
		Expenses: goalTab{
			pick:         func(m GoalMonth) goal { return goal{m.Expenses, m.ActualExpenses} },
			lessIsBetter: true,
		}.series(months),
		Profits: goalTab{pick: func(m GoalMonth) goal {
			return goal{
				m.Incomes.OrZero().Minus(m.Expenses.OrZero()),
				m.ActualIncome.OrZero().Minus(m.ActualExpenses.OrZero()),
			}
		}}.series(months),
	}
}
