package reports

import "testing"

func TestExpenseCeilingRoundsBothDeductionsAndIncludesSelfAssessedVAT(t *testing.T) {
	for _, c := range []struct {
		total, vat       string
		reverse, payer   bool
		use, coefficient int
		want             string
	}{
		{"1210", "210", false, true, 40, 60, "1159.60"},
		{"1000", "210", true, true, 40, 60, "1159.60"},
		{"1000", "210", true, false, 100, 100, "1210.00"},
		{"-1210", "-210", false, true, 40, 60, "-1159.60"},
		{"1", "0.01", false, true, 50, 50, "0.99"},
		{"1210", "210", false, true, 0, 100, "1210.00"},
	} {
		cost := ExpenseCost{Total: m(c.total), VAT: m(c.vat), ReverseCharge: c.reverse, Payer: c.payer, BusinessUse: c.use, Coefficient: c.coefficient}
		if got := s(cost.Ceiling()); got != c.want {
			t.Errorf("%+v: got %s", c, got)
		}
	}
}
