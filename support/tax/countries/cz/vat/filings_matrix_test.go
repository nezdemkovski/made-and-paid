package vat

import (
	"strings"
	"testing"
)

func TestMixedEUAcquisitionsRetainFullOutputAndOnlyEligibleInput(t *testing.T) {
	t.Parallel()
	docs := euAcquisitions()
	docs[0].DeductionPercent = new(40)
	docs[1].DeductionPercent = new(0)
	docs = append(docs, Document{Kind: Received, Number: "AT-MIDDLE", Date: "2026-11-18", PartyCountry: "AT", PartyVatNo: "ATU12345678", ReverseCharge: true, ReverseChargeCode: "2", Rows: []Row{row(0, "7500.00", "0.00")}})
	f := Compute(docs, Options{})
	kh := f.ControlStatement
	if len(kh.A2) != 2 || kh.A2[0].Number != "DE-GOODS" || kh.A2[1].Number != "AT-SERVICES" || len(f.Recapitulative) != 0 {
		t.Fatalf("acquisitions in A.2 %+v, SH %+v", kh.A2, f.Recapitulative)
	}
	if got := s(kh.A2[0].Bands.B1.VAT, kh.A2[0].Bands.B2.VAT, kh.A2[1].Bands.B1.VAT, kh.C[LineCelkZdA2]); got != "2100.00 120.00 1050.00 16000.00" {
		t.Fatal(got)
	}
	for _, tc := range []struct {
		identified                                             bool
		highBase, highTax, lowBase, lowTax, deduction, payable int64
		summary                                                string
	}{
		{false, 4000, 840, 400, 48, 888, 2382, `<Veta6 dan_zocelk="3270" odp_zocelk="888" dano_da="2382"/>`},
		{true, 0, 0, 0, 0, 0, 3270, `<Veta6 dan_zocelk="3270" dano_da="3270"/>`},
	} {
		rr := RoundReturn(ComputeReturn(docs, Options{IdentifiedPerson: tc.identified}))
		for k, want := range map[Line]int64{LinePZb23: 10000, LinePZb5: 1000, LinePSl23E: 5000, LineTriPozb: 7500, LineNarZdp23: tc.highBase, LineOdZdp23: tc.highTax, LineNarZdp5: tc.lowBase, LineOdZdp5: tc.lowTax} {
			if rr.Lines[k] != want {
				t.Errorf("identified %t, %s = %d, want %d", tc.identified, k, rr.Lines[k], want)
			}
		}
		if rr.DanZocelk != 3270 || rr.OdpZocelk != tc.deduction || rr.DanoDa != tc.payable || rr.DanoNo != 0 {
			t.Errorf("identified %t: %+v", tc.identified, rr)
		}
		payer := testTaxpayer
		payer.IdentifiedPerson = tc.identified
		x := string(mustEPO(t, EPOOptions{Form: FormReturn, Documents: docs, Period: Period{Year: 2026, Month: 11}, Taxpayer: payer, FiledOn: "2026-12-20"}))
		if !strings.Contains(x, tc.summary) || !strings.Contains(x, `<Veta3 tri_pozb="7500"/>`) {
			t.Fatal(x)
		}
	}
}

func TestSameCustomerServicesAndTriangulationRoundSeparatelyAcrossFilings(t *testing.T) {
	t.Parallel()
	sale := func(number, code, base string) Document {
		return Document{Kind: Issued, Number: number, Date: "2026-11-18", PartyCountry: "DE", PartyVatNo: "DE123456788", ReverseCharge: true, ReverseChargeCode: code, Rows: []Row{row(0, base, "0.00")}}
	}
	docs := []Document{sale("S1", "3", "300.10"), sale("T", "2", "800.60"), sale("S2", "3", "100.20")}
	f := Compute(docs, Options{})
	if f.Rounded.Lines[LinePlnSluzby] != 400 || f.Rounded.Lines[LineTriDozb] != 801 || f.Rounded.Lines[LineDodZb] != 0 || f.Rounded.DanZocelk != 0 {
		t.Fatal(f.Rounded)
	}
	kh := f.ControlStatement
	if len(kh.A1)+len(kh.A2)+len(kh.A4) != 0 || kh.A5.Any() {
		t.Fatalf("EU supplies in domestic control statement %+v", kh)
	}
	x := string(mustEPO(t, EPOOptions{Form: FormRecapitulative, Documents: docs, Period: Period{Year: 2026, Month: 11}, Taxpayer: testTaxpayer, FiledOn: "2026-12-20"}))
	for _, want := range []string{
		`<VetaR c_rad="1" k_stat="DE" c_vat="123456788" k_pln_eu="2" pln_pocet="1" pln_hodnota="801"/>`,
		`<VetaR c_rad="2" k_stat="DE" c_vat="123456788" k_pln_eu="3" pln_pocet="2" pln_hodnota="401"/>`,
	} {
		if !strings.Contains(x, want) {
			t.Errorf("missing %s in %s", want, x)
		}
	}
}

func TestMixedRatesCrossTheControlLimitBeforeApplyingTheBusinessShare(t *testing.T) {
	t.Parallel()
	purchase := func(number, reducedBase string) Document {
		d := proportionalPurchase(number, "4000.00", "840.00", 50)
		d.Rows = append(d.Rows, row(12, reducedBase, "552.86"))
		return d
	}
	docs := []Document{purchase("EXACT", "4607.14"), purchase("OVER", "4607.15")}
	f := Compute(docs, Options{})
	kh := f.ControlStatement
	if len(kh.B2) != 1 || kh.B2[0].Number != "OVER" || !kh.B2[0].Proportional {
		t.Fatalf("B.2 %+v", kh.B2)
	}
	b := kh.B2[0].Bands
	if got := s(b.B1.Base, b.B1.VAT, b.B2.Base, b.B2.VAT, kh.B3.B2.Base, kh.B3.B2.VAT); got != "2000.00 420.00 2303.58 276.43 2303.57 276.43" {
		t.Fatal(got)
	}
	if got := s(kh.C[LinePln23], kh.C[LinePln5], f.Return[LineOdpTuz23Nar], f.Return[LineOdpTuz5Nar]); got != "4000.00 4607.15 840.00 552.86" {
		t.Fatal(got)
	}
	if f.Rounded.DanoNo != 1393 || f.Rounded.DanoDa != 0 {
		t.Fatal(f.Rounded)
	}
}
