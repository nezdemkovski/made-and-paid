package vat

import (
	"regexp"
	"strings"
	"testing"
)

func proportionalPurchase(number, base, tax string, percent int) Document {
	return Document{Kind: Received, Number: number, Date: "2026-11-10", PartyCountry: "CZ", PartyVatNo: "CZ12345678",
		DeductionPercent: &percent, Rows: []Row{row(21, base, tax)}}
}

func TestProportionalDeductionReportsTheSameShareInTheControlStatementAndTheReturn(t *testing.T) {
	t.Parallel()
	docs := []Document{
		proportionalPurchase("ABOVE", "20000.00", "4200.00", 50),
		proportionalPurchase("BELOW", "6000.00", "1260.00", 50),
	}
	ks := ComputeControlStatement(docs)
	if len(ks.B2) != 1 || ks.B2[0].Number != "ABOVE" || !ks.B2[0].Proportional {
		t.Fatalf("B.2 %+v", ks.B2)
	}
	if got := s(ks.B2[0].Bands.B1.Base, ks.B2[0].Bands.B1.VAT, ks.B3.B1.Base, ks.B3.B1.VAT, ks.C[LinePln23]); got != "10000.00 2100.00 3000.00 630.00 13000.00" {
		t.Fatalf("B.2, B.3 and C: %s", got)
	}
	rr := RoundReturn(ComputeReturn(docs, Options{}))
	if rr.Lines[LinePln23] != 13000 || rr.Lines[LineOdpTuz23Nar] != 2730 || rr.OdpSumNar != 2730 {
		t.Fatalf("return %+v", rr)
	}
	opts := EPOOptions{Documents: docs, Period: Period{Year: 2026, Month: 11}, Taxpayer: testTaxpayer, FiledOn: "2026-12-20"}
	opts.Form = FormControlStatement
	kh := string(mustEPO(t, opts))
	for _, want := range []*regexp.Regexp{
		regexp.MustCompile(`<VetaB2 c_radku="1" dic_dod="12345678" c_evid_dd="ABOVE" dppd="10.11.2026" zakl_dane1="10000.00" dan1="2100.00" pomer="A" zdph_44="N"/>`),
		regexp.MustCompile(`<VetaB3 zakl_dane1="3000.00" dan1="630.00"/>`),
		regexp.MustCompile(`<VetaC [^>]*pln23="13000.00"`),
	} {
		if !want.MatchString(kh) {
			t.Errorf("missing %s in %s", want, kh)
		}
	}
	opts.Form = FormReturn
	dp := string(mustEPO(t, opts))
	if !strings.Contains(dp, `<Veta4 pln23="13000" odp_tuz23_nar="2730" odp_sum_nar="2730"/>`) || strings.Contains(dp, "odp_tuz23=") {
		t.Errorf("return XML %s", dp)
	}
}

func TestProportionalDeductionRoundsEachBandHalfAwayFromZero(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		base, tax string
		percent   int
		want      string
	}{
		{"999.99", "209.99", 33, "330.00 69.30"},
		{"100.01", "21.01", 50, "50.01 10.51"},
		{"-100.01", "-21.01", 50, "-50.01 -10.51"},
	} {
		b := ComputeControlStatement([]Document{proportionalPurchase("ROUND", tc.base, tc.tax, tc.percent)}).B3.B1
		if got := s(b.Base, b.VAT); got != tc.want {
			t.Errorf("%s + %s at %d%%: got %s, want %s", tc.base, tc.tax, tc.percent, got, tc.want)
		}
	}
}

func TestProportionalDeductionChoosesB2OrB3ByTheWholeDocument(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		base, tax string
		percent   int
		listed    bool
	}{
		{"8000.00", "1680.00", 100, false},
		{"8000.00", "1680.00", 50, false},
		{"8300.00", "1743.00", 50, true},
	} {
		ks := ComputeControlStatement([]Document{proportionalPurchase("LIMIT", tc.base, tc.tax, tc.percent)})
		if listed := len(ks.B2) == 1; listed != tc.listed || listed == ks.B3.Any() {
			t.Errorf("%s + %s at %d%%: B.2 %+v, B.3 %+v", tc.base, tc.tax, tc.percent, ks.B2, ks.B3)
		}
	}
}
