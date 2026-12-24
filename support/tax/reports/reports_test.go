package reports

import (
	"strings"
	"testing"

	"app/support/tax/decimal"
)

func m(s string) decimal.Money { return decimal.NewMoney(decimal.MustParse(s)) }

func ent(date, amount string) Entry { return Entry{Date: date, Amount: m(amount)} }

func s(ms ...decimal.Money) string {
	out := make([]string, len(ms))
	for i, x := range ms {
		out[i] = x.Rescale(2).String()
	}
	return strings.Join(out, " ")
}

func TestSum(t *testing.T) {
	t.Parallel()
	if got := Sum([]decimal.Money{m("1.005"), m("2"), m("3.10")}); s(got) != "6.11" {
		t.Fatal(s(got))
	}
}

func ptr[T any](v T) *T { return &v }

func TestReportPercentagesRoundOnceAtHalfACent(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ part, total, want string }{
		{"100.00", "2000000.01", "0.00"},
		{"100.00", "2000000.00", "0.01"},
		{"-100.00", "2000000.00", "-0.01"},
		{"-100.00", "2000000.01", "0.00"},
	} {
		part, total := m(tc.part), m(tc.total)
		goals := GoalsOf([]GoalMonth{{Incomes: total, ActualIncome: part}})
		turnover := Turnover(TurnoverOptions{Limit: total, Rows: []TurnoverRow{{Amount: part}}})
		delta := change{current: total.Plus(part), previous: total}
		for name, got := range map[string]decimal.Money{
			"goal": *goals.Invoices.Total.Fulfilment, "turnover": turnover.Share, "change": *delta.percent(),
		} {
			if s(got) != tc.want {
				t.Errorf("%s %s / %s: got %s, want %s", name, tc.part, tc.total, s(got), tc.want)
			}
		}
	}
}
