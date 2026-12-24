package reports

import (
	"testing"

	"github.com/invopop/gobl/currency"
)

func TestUnpaidNetRoundsTheOutstandingShareInReportCurrency(t *testing.T) {
	for _, c := range []struct {
		unit                   currency.Code
		total, vat, owed, want string
	}{
		{"CZK", "1210", "210", "605", "500.00"},
		{"EUR", "2", "1.99", "1", "0.01"},
		{"USD", "0", "0", "0", "0.00"},
		{"JPY", "3", "1", "1", "1"},
		{"KWD", "3", "1", "1", "0.667"},
	} {
		if got := UnpaidNet(m(c.total), m(c.vat), m(c.owed).In(c.unit)).Amount.String(); got != c.want {
			t.Errorf("%s: got %s, want %s", c.unit, got, c.want)
		}
	}
}
