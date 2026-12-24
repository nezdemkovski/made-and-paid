package decimal

import (
	"encoding/json"
	"testing"

	"github.com/invopop/gobl/num"
)

func TestMoneyJSON(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, in, out string
	}{
		{name: "decimal string", in: `"1000.4"`, out: "1000.40"},
		{name: "JSON number", in: `21`, out: "21.00"},
		{name: "rounded half away from zero", in: `"-1.005"`, out: "-1.01"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var m Money
			if err := json.Unmarshal([]byte(tc.in), &m); err != nil {
				t.Fatal(err)
			}
			if out, err := json.Marshal(m); err != nil || string(out) != tc.out {
				t.Fatalf("%s %v", out, err)
			}
		})
	}
}

func TestZeroBalanceInheritsCurrencyPrecisionFromFirstEntry(t *testing.T) {
	t.Parallel()
	entry := NewMoney(MustParse("1.234")).In("KWD")
	balances := []Money{ZeroMoney().Plus(entry), ZeroMoney().Minus(entry)}
	if got, err := json.Marshal(balances); err != nil || string(got) != `[1.234,-1.234]` {
		t.Fatalf("KWD balances %s, error %v", got, err)
	}
}

func TestMoneyRefusesWhatIsNotANumber(t *testing.T) {
	t.Parallel()
	var m Money
	if err := json.Unmarshal([]byte(`"abc"`), &m); err == nil {
		t.Fatal("no error")
	}
}

func TestQuantityJSON(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, in, out string
	}{
		{name: "whole", in: `"15.000"`, out: "15"},
		{name: "trailing zeros trimmed", in: `10.50`, out: "10.5"},
		{name: "three decimals", in: `"-0.0005"`, out: "-0.001"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var q Quantity
			if err := json.Unmarshal([]byte(tc.in), &q); err != nil {
				t.Fatal(err)
			}
			if out, err := json.Marshal(q); err != nil || string(out) != tc.out {
				t.Fatalf("%s %v", out, err)
			}
		})
	}
}

func TestMoneyArithmetic(t *testing.T) {
	t.Parallel()
	a, b := NewMoney(MustParse("10.005")), NewMoney(MustParse("0.5"))
	if got := a.Plus(b).Round().String(); got != "10.51" {
		t.Errorf("plus %s", got)
	}
	if got := a.Minus(b).String(); got != "9.505" {
		t.Errorf("minus %s", got)
	}
	if got := (Money{}).OrZero().String(); got != "0.00" {
		t.Errorf("or zero %s", got)
	}
	if got := (Money{}).Round().String(); got != "0.00" {
		t.Errorf("round %s", got)
	}
}

func TestDecimalPrecisionAndRounding(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, got, want string }{
		{"ceil up", Ceil(MustParse("17138.45")).String(), "17139"},
		{"ceil whole", Ceil(MustParse("17139.00")).String(), "17139"},
		{"ceil negative", Ceil(MustParse("-1.5")).String(), "-1"},
		{"min", Min(MustParse("2"), MustParse("1.5")).String(), "1.5"},
		{"max", Max(MustParse("2"), MustParse("1.5")).String(), "2"},
		{"mul keeps six more decimals", Mul(MustParse("48967"), MustParse("0.35")).String(), "17138.450000"},
		{"div keeps eight more decimals", Div(MustParse("1"), MustParse("3")).String(), "0.33333333"},
		{"div by zero", Div(MustParse("1"), MustParse("0")).String(), "0.00000000"},
	} {
		if tc.got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.name, tc.got, tc.want)
		}
	}
}

func TestAddAndSubKeepTheMorePrecise(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, a, b, sum, diff string }{
		{"whole and cents", "150", "120.50", "270.50", "29.50"},
		{"cents and whole", "120.50", "150", "270.50", "-29.50"},
		{"many decimals", "1000", "0.123456", "1000.123456", "999.876544"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, b := MustParse(tc.a), MustParse(tc.b)
			if got := Add(a, b).String(); got != tc.sum {
				t.Errorf("add %s", got)
			}
			if got := Sub(a, b).String(); got != tc.diff {
				t.Errorf("sub %s", got)
			}
		})
	}
}

func TestProportion(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ amount, part, total, want string }{
		{"99.99", "9500000000000", "1000000000000", "949.91"},
		{"100.00", "9500000000000", "1000000000000", "950.00"},
		{"-100.01", "9500000000000", "1000000000000", "-950.10"},
		{"100.01", "40000000000000000", "80000000000000000.10", "50.00"},
		{"100.01", "40000000000000000", "80000000000000000", "50.01"},
		{"80000000000000000", "80000000000000000", "80000000000000000", "80000000000000000.00"},
		{"0.01", "10000", "20000.01", "0.00"},
		{"0.01", "1", "2", "0.01"},
		{"-0.01", "1", "2", "-0.01"},
		{"-0.01", "-1", "-2", "-0.01"},
		{"10", "-1", "-4", "2.50"},
		{"999999999999.99", "999999999999.98", "999999999999.99", "999999999999.98"},
		{"999999999999.99", "1", "2", "500000000000.00"},
		{"99.99", "1", "3", "33.33"},
		{"100.00", "1", "3", "33.33"},
		{"100.01", "1", "3", "33.34"},
		{"-100.00", "1", "3", "-33.33"},
		{"25", "0", "100", "0.00"},
		{"25", "10", "0", "0.00"},
	} {
		got := Proportion(Share{Amount: MustParse(tc.amount), Part: MustParse(tc.part), Total: MustParse(tc.total)})
		if got.String() != tc.want {
			t.Errorf("%+v got %s", tc, got)
		}
	}
}

func TestSummingMixedPrecisionsKeepsTheFractionAfterCancellation(t *testing.T) {
	t.Parallel()
	gross, credit, fee := Int(100), MustParse("-100.00"), MustParse("0.00499")
	for _, got := range []string{Sum(gross, fee, credit).String(), Sum(credit, gross, fee).String()} {
		if got != "0.00499" {
			t.Errorf("remaining fee %s, want 0.00499", got)
		}
	}
	if got := Sum().String(); got != "0.00" {
		t.Errorf("empty total %s", got)
	}
}

func TestMalformedQuantityLeavesThePreviousQuantityIntact(t *testing.T) {
	t.Parallel()
	q := NewQuantity(MustParse("1.125"))
	err := json.Unmarshal([]byte(`"1.2.5"`), &q)
	if err == nil || err.Error() != "amount must contain 0 or 1 decimal separators: 1.2.5" || q.String() != "1.125" {
		t.Fatalf("quantity %s, error %v", q, err)
	}
}

func TestMustParseRejectsAnAmbiguousDecimalSeparator(t *testing.T) {
	t.Parallel()
	defer func() {
		cause, ok := recover().(error)
		if !ok || cause.Error() != "decimal: amount must contain 0 or 1 decimal separators: 1.2.5" {
			t.Errorf("MustParse panic %v", cause)
		}
	}()
	MustParse("1.2.5")
}

func TestIncludedVATKeepsHalfASubunitUntilCurrencyRounding(t *testing.T) {
	t.Parallel()
	rate := num.MakePercentage(12, 2)
	for _, tc := range []struct{ gross, want string }{{"0.14", "0.02"}, {"-0.14", "-0.02"}, {"0.28", "0.03"}, {"0.140", "0.015"}} {
		if got := IncludedVAT(MustParse(tc.gross), rate).String(); got != tc.want {
			t.Errorf("%s: %s, want %s", tc.gross, got, tc.want)
		}
	}
}
