package reports

import (
	"testing"

	"app/support/tax/decimal"
)

func TestLocalPaymentRoundsOnceAndPreservesRefunds(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ amount, rate, want string }{
		{"46.07", "24.495", "1128.48"}, {"1", "24.495", "24.50"}, {"-1", "24.495", "-24.50"},
	} {
		if got := s(LocalAmount(Conversion{Amount: m(tc.amount).Amount, Rate: m(tc.rate).Amount})); got != tc.want {
			t.Fatal(got)
		}
	}
	split := SplitLocalPayment(LocalPaymentInput{Amount: m("-2503"), Previous: m("-250"), DocumentVAT: m("-633.60")})
	if got := s(split.Net, split.VAT); got != "-2119.40 -383.60" {
		t.Fatal(got)
	}
}

func TestLocalDealValueUsesStoredPrecision(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ amount, rate, want string }{
		{"33.33", "24.495", "816.42"}, {"33.334", "24.4950001", "816.42"}, {"100000", "24.4950001", "2449500.00"},
	} {
		if got := s(LocalDealAmount(Conversion{Amount: m(tc.amount).Amount, Rate: m(tc.rate).Amount})); got != tc.want {
			t.Errorf("%+v got %s", tc, got)
		}
	}
}

func TestLocalUnitPrice(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ price, rate, want string }{
		{"33.33", "24.495", "816.41835"},
		{"0.00499", "1", "0.00499"},
		{"1.005", "1", "1.00500"},
		{"0.00001", "24.5", "0.00025"},
	} {
		got := LocalUnitPrice(Conversion{Amount: decimal.MustParse(tc.price), Rate: decimal.MustParse(tc.rate)})
		if got.Amount.String() != tc.want {
			t.Errorf("%s at %s: got %s, want %s", tc.price, tc.rate, got.Amount, tc.want)
		}
	}
}
