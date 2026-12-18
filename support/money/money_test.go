package money_test

import (
	"testing"

	"github.com/invopop/gobl/num"
	"go.laravel.com/numeric"

	"app/support/money"
)

func TestLedgerAmountsFitWithoutRounding(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ currency, input, want string }{
		{"CZK", "-999999999999.9900", "-999999999999.99"},
		{"EUR", "1000000000000", ""},
		{"USD", "-1000000000000.00", ""},
		{"EUR", "0.001", ""},
		{"JPY", "999999999999.00", "999999999999"},
		{"JPY", "-0.1", ""},
		{"KWD", "-999999999999.9990", "-999999999999.999"},
		{"KWD", "1.2", "1.200"},
		{"KWD", "0.0001", ""},
	} {
		amount := numeric.MustParse(tc.input)
		if !money.FitsCurrency(amount, tc.currency) {
			if tc.want != "" {
				t.Errorf("%s %s was rejected, want %s", tc.input, tc.currency, tc.want)
			}
			continue
		}
		if tc.want == "" {
			t.Errorf("%s %s would lose precision or exceed the storage limit", tc.input, tc.currency)
		} else if got := money.WithPrecision(amount, tc.currency).String(); got != tc.want {
			t.Errorf("%s %s: got %s, want %s", tc.input, tc.currency, got, tc.want)
		}
	}
}

func TestFractionalRateKeepsPercentagePointsAcrossGOBL(t *testing.T) {
	t.Parallel()
	p, err := money.ToPercentage(numeric.MustParse("7.12500"))
	if err != nil {
		t.Fatal(err)
	}
	if got := p.Base(); got.Compare(num.MakeAmount(7125, 5)) != 0 {
		t.Errorf("GOBL factor %s, want 0.07125", got)
	}
	if got := money.FromPercentage(p).String(); got != "7.125" {
		t.Errorf("stored rate %s, want 7.125", got)
	}
}
