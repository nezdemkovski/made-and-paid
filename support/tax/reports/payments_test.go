package reports

import "testing"

func TestMonthlyPaymentsCombineSignedAmountsWithoutRounding(t *testing.T) {
	t.Parallel()
	var entries []Entry
	for _, e := range []Entry{ent("2025-12-01", "30"), ent("2026-01-01", "10.005"), ent("2026-01-01", "-1.001")} {
		entries = AppendByDateOwned(entries, e)
	}
	if len(entries) != 2 || entries[0].Date != "2025-12-01" || entries[1].Date != "2026-01-01" || s(entries[0].Amount, entries[1].Amount) != "30.00 9.00" {
		t.Fatal(entries)
	}
}

func TestLocalPaymentsSettleVATFirst(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ paid, previous, want string }{
		{"250", "0", "0.00 250.00"},
		{"383.60", "250", "0.00 383.60"},
		{"2503", "0", "1869.40 633.60"},
		{"1128.48", "2503", "1128.48 0.00"},
		{"383.61", "250", "0.01 383.60"},
	} {
		t.Run(tc.paid+" after "+tc.previous, func(t *testing.T) {
			t.Parallel()
			split := SplitLocalPayment(LocalPaymentInput{Amount: m(tc.paid), Previous: m(tc.previous), DocumentVAT: m("633.60")})
			if got := s(split.Net, split.VAT); got != tc.want {
				t.Errorf("%s after %s: got %s, want %s", tc.paid, tc.previous, got, tc.want)
			}
		})
	}
}

func TestRefundsReverseTheVATTheyPaid(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		vat      string
		payments []string
		want     []string
		total    string
	}{
		{"pay then refund", "21", []string{"121", "-121"}, []string{"100.00 21.00", "-100.00 -21.00"}, "0.00 0.00"},
		{"overpay then refund the excess", "21", []string{"150", "-29"}, []string{"129.00 21.00", "-29.00 0.00"}, "100.00 21.00"},
		{"partial refund above the VAT", "21", []string{"121", "-50"}, []string{"100.00 21.00", "-50.00 0.00"}, "50.00 21.00"},
		{"partial refund into the VAT", "21", []string{"121", "-110"}, []string{"100.00 21.00", "-100.00 -10.00"}, "0.00 11.00"},
		{"credit note paid then reversed", "-21", []string{"-121", "121"}, []string{"-100.00 -21.00", "100.00 21.00"}, "0.00 0.00"},
		{"refund then pay again", "21", []string{"121", "-121", "121"}, []string{"100.00 21.00", "-100.00 -21.00", "100.00 21.00"}, "100.00 21.00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			previous, net, vat := m("0"), m("0"), m("0")
			for i, paid := range tc.payments {
				split := SplitLocalPayment(LocalPaymentInput{Amount: m(paid), Previous: previous, DocumentVAT: m(tc.vat)})
				if got := s(split.Net, split.VAT); got != tc.want[i] {
					t.Errorf("payment %d of %s: got %s, want %s", i+1, paid, got, tc.want[i])
				}
				previous, net, vat = previous.Plus(m(paid)), net.Plus(split.Net), vat.Plus(split.VAT)
			}
			if got := s(net, vat); got != tc.total {
				t.Errorf("totals: got %s, want %s", got, tc.total)
			}
		})
	}
}

func TestPartialPaymentsReconcileAcrossPeriods(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ amount, vat, first, last string }{
		{"60.53", "21.01", "39.52 21.01", "60.53 0.00"},
		{"-60.53", "-21.01", "-39.52 -21.01", "-60.53 0.00"},
	} {
		p := LocalPaymentInput{Amount: m(tc.amount), DocumentVAT: m(tc.vat), Previous: m("0")}
		first := SplitLocalPayment(p)
		p.Previous = p.Amount
		last := SplitLocalPayment(p)
		if s(first.Net, first.VAT) != tc.first || s(last.Net, last.VAT) != tc.last {
			t.Fatal(s(first.Net, first.VAT, last.Net, last.VAT))
		}
	}
}

func TestAdvanceVATFollowsCumulativeGrossIncludingRefundsAndOverpayment(t *testing.T) {
	t.Parallel()
	total := m("242")
	for _, tt := range []struct{ prior, paid, net, vat string }{
		{"0", "121", "100.00", "21.00"},
		{"121", "122", "101.00", "21.00"},
		{"243", "-122", "-101.00", "-21.00"},
		{"121", "-122", "-101.00", "-21.00"},
		{"0", "0.03", "0.02", "0.01"},
		{"0.03", "0.03", "0.03", "0.00"},
	} {
		got := SplitLocalPayment(LocalPaymentInput{Previous: m(tt.prior), Amount: m(tt.paid), DocumentVAT: m("42"), AdvanceTotal: &total})
		if s(got.Net, got.VAT) != tt.net+" "+tt.vat {
			t.Errorf("%s after %s: %+v", tt.paid, tt.prior, got)
		}
	}
}

func TestAdvanceVATUsesThePaymentsConversionAfterCappingTheOriginalGross(t *testing.T) {
	t.Parallel()
	total, paid := m("242"), m("121")
	split := SplitLocalPayment(LocalPaymentInput{Amount: m("3267"), OriginalAmount: &paid, Previous: m("121"), DocumentVAT: m("42"), AdvanceTotal: &total})
	if s(split.Net, split.VAT) != "2700.00 567.00" {
		t.Fatal(split)
	}
}
