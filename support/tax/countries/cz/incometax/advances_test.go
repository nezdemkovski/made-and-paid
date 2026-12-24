package incometax

import (
	"testing"

	"app/support/tax/country"
)

func TestReplacementAdvanceAffectsCurrentBalanceAndFuturePaymentsOnlyReduceAnnualDebt(t *testing.T) {
	t.Parallel()
	in := baseEstimate()
	in.AccountingType, in.Months = FlatTax, 2
	in.Advances = []Advance{
		{Month: 2, IncomeTax: m("40")},
		{Month: 2, IncomeTax: m("250")},
		{Month: 3, IncomeTax: m("800")},
	}
	tax := rowOf(t, estimate(t, in), country.LevyIncomeTax)
	if got := s(tax.Due, tax.Paid, tax.Balance, tax.Difference, tax.Underpayment); got != "200.00 250.00 -50.00 50.00 150.00" {
		t.Errorf("due, paid, balance, difference and annual underpayment: %s", got)
	}
}
