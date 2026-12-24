package reports

import (
	"testing"

	"github.com/invopop/gobl/num"

	"app/support/tax/decimal"
)

func TestRefundsAndRepaymentsConserveNetAndVATAcrossTheTaxBoundary(t *testing.T) {
	t.Parallel()
	money := func(cents int64) decimal.Money { return decimal.NewMoney(num.MakeAmount(cents, 2)) }
	for _, tax := range []int64{-2101, -1, 0, 1, 2101} {
		for _, paid := range []int64{-12100, -2102, -2101, -2100, -1, 0, 1, 2100, 2101, 2102, 12100} {
			for _, change := range []int64{-12100, -2101, -1, 0, 1, 2101, 12100} {
				first := SplitLocalPayment(LocalPaymentInput{Amount: money(paid), Previous: money(0), DocumentVAT: money(tax)})
				second := SplitLocalPayment(LocalPaymentInput{Amount: money(change), Previous: money(paid), DocumentVAT: money(tax)})
				total := paid + change
				var vat int64
				switch {
				case total > 0 && tax > 0:
					vat = min(total, tax)
				case total < 0 && tax < 0:
					vat = max(total, tax)
				}
				if first.VAT.Plus(second.VAT).Compare(money(vat).Amount) != 0 ||
					first.Net.Plus(second.Net).Compare(money(total-vat).Amount) != 0 ||
					second.Net.Plus(second.VAT).Compare(money(change).Amount) != 0 {
					t.Fatalf("cents: tax %d, paid %d, change %d: %+v then %+v, want net %d VAT %d", tax, paid, change, first, second, total-vat, vat)
				}
			}
		}
	}
}

func TestTurnoverCorrectionsCrossEitherConfiguredLimitOnlyAboveEquality(t *testing.T) {
	t.Parallel()
	for _, limit := range []string{"2000000", "2536500"} {
		for _, correction := range []string{"-100.01", "-100.00", "-99.99"} {
			for _, abroad := range []bool{false, true} {
				rows := []TurnoverRow{{Amount: m(limit)}, {Amount: m("100"), Abroad: abroad}, {Amount: m(correction), Abroad: abroad}}
				got := Turnover(TurnoverOptions{Rows: rows, Limit: m(limit)})
				if got.Exceeded != (correction == "-99.99") || got.Share.String() != "100.00" {
					t.Errorf("limit %s, correction %s, abroad %t: %+v", limit, correction, abroad, got)
				}
			}
		}
	}
}
