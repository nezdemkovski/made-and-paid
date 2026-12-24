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

func TestUnknownCurrencyAllowsCentsButRejectsFinerLedgerAmounts(t *testing.T) {
	t.Parallel()
	if !money.FitsCurrency(numeric.MustParse("-2.5000"), "ZZZ") || money.FitsCurrency(numeric.MustParse("-2.501"), "ZZZ") {
		t.Fatal("unknown currency must accept -2.50 and reject -2.501")
	}
}

func TestTooManyWholeDigitsCannotBecomeAnAmountOrRate(t *testing.T) {
	t.Parallel()
	limit := numeric.MustParse("999999999999999999")
	if got, err := money.ToAmount(limit); err != nil || got.String() != limit.String() {
		t.Fatalf("18-digit amount: %v, %v", got, err)
	}
	overflow := numeric.MustParse("1000000000000000000")
	const reason = "1000000000000000000: amount '1000000000000000000' has too many digits (19), maximum is 18"
	if got, err := money.ToAmount(overflow); err == nil || err.Error() != "money: amount "+reason || !got.IsZero() {
		t.Fatalf("amount %v, error %v", got, err)
	}
	if got, err := money.ToPercentage(overflow); err == nil || err.Error() != "money: rate "+reason || !got.Base().IsZero() {
		t.Fatalf("rate %v, error %v", got, err)
	}
	defer func() {
		cause, ok := recover().(error)
		if !ok || cause.Error() != "money: amount "+reason {
			t.Errorf("MustAmount panic %v", cause)
		}
	}()
	money.MustAmount(overflow)
}

func TestPlainNormalizesSignedZeroWithoutLosingSmallRefunds(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ input, want string }{
		{"-0.000", "0"},
		{"-0.00100", "-0.001"},
		{"-10.00", "-10"},
	} {
		if got := money.Plain(numeric.MustParse(tc.input)); got != tc.want {
			t.Errorf("Plain(%s) = %q, want %q", tc.input, got, tc.want)
		}
	}
}
