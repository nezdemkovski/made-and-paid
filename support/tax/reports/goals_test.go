package reports

import "testing"

func TestGoals(t *testing.T) {
	t.Parallel()
	out := GoalsOf([]GoalMonth{{Incomes: m("1000"), Expenses: m("300"), ActualIncome: m("750"), ActualExpenses: m("400")}})
	inv, exp := out.Invoices.Months[0], out.Expenses.Months[0]
	if s(inv.Difference, *inv.Fulfilment) != "-250.00 75.00" || !inv.Behind || !exp.Behind || s(out.Profits.Total.Plan) != "700.00" {
		t.Fatalf("goals %+v %+v", inv, exp)
	}
	if empty := GoalsOf([]GoalMonth{{}}); empty.Invoices.Months[0].Fulfilment != nil {
		t.Fatalf("no plan %+v", empty.Invoices.Months[0])
	}
}

func TestAnnualGoalAcrossLargeMonths(t *testing.T) {
	t.Parallel()
	months := make([]GoalMonth, 10)
	for i := range months {
		months[i] = GoalMonth{Incomes: m("100000000000.00"), ActualIncome: m("950000000000.00")}
	}
	series := GoalsOf(months).Invoices
	if got := series.Total.Fulfilment.String(); got != "950.00" {
		t.Fatalf("plan %s actual %s monthly %s total %s, want 950.00", series.Total.Plan, series.Total.Actual, series.Months[0].Fulfilment, got)
	}
}
