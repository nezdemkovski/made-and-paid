package vat

import (
	"fmt"
	"strings"
	"testing"
)

func euAcquisitions() []Document {
	return []Document{
		{Kind: Received, ID: 1, Number: "DE-GOODS", Date: "2026-11-10", PartyCountry: "DE", PartyVatNo: "DE123456788",
			ReverseCharge: true, ReverseChargeCode: "0", Rows: []Row{row(21, "10000.00", "2100.00"), row(12, "1000.00", "120.00")}},
		{Kind: Received, ID: 2, Number: "AT-SERVICES", Date: "2026-11-12", PartyCountry: "AT", PartyVatNo: "ATU12345678",
			ReverseCharge: true, ReverseChargeCode: "3", Rows: []Row{row(21, "5000.00", "1050.00")}},
	}
}

func TestEUAcquisitionsOfGoodsAndServicesUseTheirOwnReturnLines(t *testing.T) {
	t.Parallel()
	rr := RoundReturn(ComputeReturn(euAcquisitions(), Options{}))
	l := rr.Lines
	got := fmt.Sprint(l[LinePZb23], l[LineDanPzb23], l[LinePZb5], l[LineDanPzb5], l[LinePSl23E], l[LineDanPsl23E], l[LinePSl5E], l[LineDanPsl5E],
		l[LineNarZdp23], l[LineOdZdp23], l[LineNarZdp5], l[LineOdZdp5], rr.DanZocelk, rr.OdpZocelk, rr.DanoDa)
	if want := "10000 2100 1000 120 5000 1050 0 0 15000 3150 1000 120 3270 3270 0"; got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
	identified := RoundReturn(ComputeReturn(euAcquisitions(), Options{IdentifiedPerson: true}))
	if identified.Lines[LineDanPzb23] != 2100 || identified.Lines[LineOdZdp23] != 0 || identified.DanoDa != 3270 {
		t.Fatalf("identified person %+v", identified)
	}
}

func TestEUAcquisitionsOfGoodsStayInTheControlStatementA2(t *testing.T) {
	t.Parallel()
	ks := ComputeControlStatement(euAcquisitions())
	if len(ks.A2) != 2 {
		t.Fatalf("A.2 %+v", ks.A2)
	}
	goods, services := ks.A2[0].Bands, ks.A2[1].Bands
	if got := s(goods.B1.Base, goods.B1.VAT, goods.B2.Base, goods.B2.VAT, services.B1.Base, services.B1.VAT, ks.C[LineCelkZdA2]); got != "10000.00 2100.00 1000.00 120.00 5000.00 1050.00 16000.00" {
		t.Fatal(got)
	}
}

func TestEUAcquisitionsInTheReturnXML(t *testing.T) {
	t.Parallel()
	x := string(mustEPO(t, EPOOptions{Form: FormReturn, Documents: euAcquisitions(), Period: Period{Year: 2026, Month: 11},
		Taxpayer: testTaxpayer, FiledOn: "2026-12-20"}))
	for _, want := range []string{
		`<Veta1 p_zb23="10000" dan_pzb23="2100" p_zb5="1000" dan_pzb5="120" p_sl23_e="5000" dan_psl23_e="1050"/>`,
		`<Veta6 dan_zocelk="3270" odp_zocelk="3270"/>`,
	} {
		if !strings.Contains(x, want) {
			t.Errorf("missing %s in %s", want, x)
		}
	}
	if strings.Contains(x, "<Veta3") {
		t.Errorf("unexpected triangular trade in %s", x)
	}
}

func TestReceivedEUReverseChargeLineFollowsTheSupplyCode(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		code           string
		base, tax      Line
		deducted, inA2 bool
	}{
		{"0", LinePZb23, LineDanPzb23, true, true},
		{"1", LinePZb23, LineDanPzb23, true, true},
		{"2", LineTriPozb, "", false, false},
		{"3", LinePSl23E, LineDanPsl23E, true, true},
		{"", LinePSl23E, LineDanPsl23E, true, true},
	} {
		t.Run("code "+tc.code, func(t *testing.T) {
			t.Parallel()
			d := Document{Kind: Received, ID: 1, Number: "EU-1", Date: "2026-11-10", PartyCountry: "DE", PartyVatNo: "DE123456788",
				ReverseCharge: true, ReverseChargeCode: tc.code, Rows: []Row{row(21, "2000.00", "420.00")}}
			f := Compute([]Document{d}, Options{})
			l := f.Rounded.Lines
			want := map[Line]int64{tc.base: 2000}
			if tc.tax != "" {
				want[tc.tax] = 420
			}
			if tc.deducted {
				want[LineNarZdp23], want[LineOdZdp23] = 2000, 420
			}
			for k, v := range l {
				if v != want[k] {
					t.Errorf("%s = %d, want %d", k, v, want[k])
				}
			}
			if got := len(f.ControlStatement.A2) == 1; got != tc.inA2 {
				t.Errorf("A.2 %+v", f.ControlStatement.A2)
			}
		})
	}
}

func TestIssuedEUSuppliesUseTheLineOfTheirSupplyCode(t *testing.T) {
	t.Parallel()
	var docs []Document
	for i, sale := range []struct{ code, base string }{{"0", "10000.00"}, {"1", "2000.00"}, {"2", "3000.00"}, {"3", "4000.00"}} {
		docs = append(docs, Document{Kind: Issued, ID: i + 1, Number: "EU-" + sale.code, Date: "2026-11-15", PartyCountry: "DE", PartyVatNo: "DE123456788",
			ReverseCharge: true, ReverseChargeCode: sale.code, Rows: []Row{row(0, sale.base, "0")}})
	}
	f := Compute(docs, Options{})
	l := f.Rounded.Lines
	if got := fmt.Sprint(l[LineDodZb], l[LinePlnSluzby], l[LineTriDozb], l[LinePlnOst]); got != "12000 4000 3000 0" {
		t.Fatalf("lines 20 21 31 26: %s", got)
	}
	if got := fmt.Sprint(f.Recapitulative); got != "[{DE 123456788 0 10000 1} {DE 123456788 1 2000 1} {DE 123456788 2 3000 1} {DE 123456788 3 4000 1}]" {
		t.Fatalf("recapitulative %s", got)
	}
	if got := f.Return.Summary().EUServices; s(got) != "19000.00" {
		t.Fatalf("EU supplies %s", s(got))
	}
	x := string(mustEPO(t, EPOOptions{Form: FormReturn, Documents: docs, Period: Period{Year: 2026, Month: 11}, Taxpayer: testTaxpayer, FiledOn: "2026-12-20"}))
	for _, want := range []string{`<Veta2 dod_zb="12000" pln_sluzby="4000"/>`, `<Veta3 tri_dozb="3000"/>`} {
		if !strings.Contains(x, want) {
			t.Errorf("missing %s in %s", want, x)
		}
	}
}
