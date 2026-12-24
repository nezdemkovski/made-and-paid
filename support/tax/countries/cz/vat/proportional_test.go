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
		{"8264.46", "1735.54", 50, false},
		{"8264.47", "1735.54", 50, true},
		{"-8264.46", "-1735.54", 50, false},
		{"-8264.47", "-1735.54", 50, true},
		{"8300.00", "1743.00", 50, true},
	} {
		ks := ComputeControlStatement([]Document{proportionalPurchase("LIMIT", tc.base, tc.tax, tc.percent)})
		if listed := len(ks.B2) == 1; listed != tc.listed || listed == ks.B3.Any() {
			t.Errorf("%s + %s at %d%%: B.2 %+v, B.3 %+v", tc.base, tc.tax, tc.percent, ks.B2, ks.B3)
		}
	}
}

func TestSelectedCarCapsInputBeforeBusinessUseAndRepeatsItOnlyForInformation(t *testing.T) {
	t.Parallel()
	car := proportionalPurchase("CAR", "3000000.00", "630000.00", 40)
	car.VATCarLimit = true
	ordinary := car
	ordinary.Number = "EQUIPMENT"
	ordinary.VATCarLimit = false
	docs := []Document{car, ordinary}
	f := Compute(docs, Options{})
	if len(f.ControlStatement.B2) != 2 {
		t.Fatal(f.ControlStatement.B2)
	}
	b := f.ControlStatement.B2
	if got := s(b[0].Bands.B1.Base, b[0].Bands.B1.VAT, b[1].Bands.B1.VAT, f.ControlStatement.C[LinePln23]); got != "1200000.00 168000.00 252000.00 2400000.00" {
		t.Fatal(got)
	}
	opts := EPOOptions{Form: FormReturn, Documents: docs, Period: Period{Year: 2026, Month: 11}, Taxpayer: testTaxpayer, FiledOn: "2026-12-20"}
	x := string(mustEPO(t, opts))
	if !strings.Contains(x, `<Veta4 pln23="2400000" odp_tuz23_nar="420000" nar_maj="1200000" od_maj="168000" odp_sum_nar="420000"/>`) || !strings.Contains(x, `<Veta6 odp_zocelk="420000" dano_no="420000"/>`) {
		t.Fatal(x)
	}
	opts.Form = FormControlStatement
	if kh := string(mustEPO(t, opts)); !strings.Contains(kh, `c_evid_dd="CAR" dppd="10.11.2026" zakl_dane1="1200000.00" dan1="168000.00" pomer="A"`) {
		t.Fatal(kh)
	}
}

func TestCarAcquisitionCapsOnlyInputOnEUReverseCharge(t *testing.T) {
	t.Parallel()
	car := proportionalPurchase("CAR", "10000000.00", "2100000.00", 100)
	car.VATCarLimit = true
	car.ReverseCharge, car.ReverseChargeCode, car.PartyCountry, car.PartyVatNo = true, "0", "DE", "DE123456788"
	f := Compute([]Document{car}, Options{})
	if got := s(f.Return[LineDanPzb23], f.Return[LineNarZdp23], f.Return[LineOdZdp23], f.Return[LineNarMaj], f.Return[LineOdMaj], f.ControlStatement.A2[0].Bands.B1.VAT); got != "2100000.00 10000000.00 420000.00 10000000.00 420000.00 2100000.00" || f.Rounded.DanoDa != 1680000 {
		t.Fatal(got, f.Rounded)
	}
	car.Rows = []Row{row(21, "1000000.00", "210000.00")}
	if r := ComputeReturn([]Document{car}, Options{}); s(r[LineOdMaj], r[LineOdZdp23]) != "210000.00 210000.00" {
		t.Fatal(r)
	}
	if r := ComputeReturn([]Document{car}, Options{IdentifiedPerson: true}); !r[LineOdMaj].IsZero() || !r[LineNarMaj].IsZero() {
		t.Fatal(r)
	}
}

func TestMixedDeductionAppliesOnceToTheRoundedReducedColumn(t *testing.T) {
	mixed := proportionalPurchase("A", "1000", "210", 50)
	mixed.VATCoefficient = new(60)
	full := proportionalPurchase("B", "1000", "210", 100)
	opts := EPOOptions{Form: FormReturn, Documents: []Document{mixed, full}, Period: Period{Year: 2026, Month: 11}, Taxpayer: testTaxpayer, FiledOn: "2026-12-20"}
	x := string(mustEPO(t, opts))
	for _, part := range []string{`pln23="1500"`, `odp_tuz23_nar="210"`, `odp_tuz23="105"`, `odp_sum_nar="210"`, `odp_sum_kr="105"`, `koef_p20_nov="60"`, `odp_uprav_kf="63"`, `odp_zocelk="273"`} {
		if !strings.Contains(x, part) {
			t.Errorf("missing %s in %s", part, x)
		}
	}
	full.VATCoefficient = new(75)
	opts.Documents[1] = full
	if opts.Restrictions()[FormReturn] != MixedCoefficients {
		t.Fatal("inconsistent coefficients allowed")
	}
	full.VATCoefficient = new(0)
	opts.Documents = []Document{full}
	if x := string(mustEPO(t, opts)); !strings.Contains(x, `koef_p20_nov="0"`) || strings.Contains(x, `odp_zocelk="210"`) {
		t.Fatal(x)
	}
}

func TestDatedCommissioningReportsTheMixedAssetOnceWithoutReclaimingIt(t *testing.T) {
	t.Parallel()
	car := proportionalPurchase("CAR", "3000000", "630000", 40)
	car.VATCarLimit = true
	car.CarUseDated = true
	car.VATCoefficient = new(60)
	purchase := RoundReturn(ComputeReturn([]Document{car}, Options{}))
	if purchase.Lines[LineNarMaj] != 0 || purchase.OdpZocelk != 100800 {
		t.Fatal(purchase)
	}
	use := Options{CommissionedCars: []Document{car}}
	later := RoundReturn(ComputeReturn(nil, use))
	if later.Lines[LineNarMaj] != 1200000 || later.Lines[LineOdkrMaj] != 168000 || later.OdpZocelk != 0 || later.OdpSumKr != 0 {
		t.Fatal(later)
	}
	same := RoundReturn(ComputeReturn([]Document{car}, use))
	if same.Lines[LineOdkrMaj] != 168000 || same.OdpZocelk != 100800 {
		t.Fatal(same)
	}
}
